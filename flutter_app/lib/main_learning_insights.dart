import 'dart:math' as math;

import 'package:fl_chart/fl_chart.dart';
import 'package:material_ui/material_ui.dart';
import 'package:intl/intl.dart' show DateFormat;

import 'l10n/gen/app_localizations.dart';
import 'main_routing.dart';
import 'main_shared.dart';
import 'main_spacing.dart';
import 'main_theme.dart';

// The parts of the Learned view that show how routing learns: the weekly
// rhythm it paces free limits by, how long it expects an answer to take, how it
// forgets, and (under Advanced) the raw numbers behind them.

double _num(Object? value) => value is num ? value.toDouble() : 0;
double? _maybe(Object? value) => value is num ? value.toDouble() : null;
String _percent(double value) => '${(value * 100).round()} %';
List<Map> _maps(Object? value) => ((value as List?) ?? const <Object>[]).cast<Map>();

// Used for the answer length while there is too little history of one's own.
const double _generalAnswerTokens = 400;

// Prompt-size buckets are powers of two: 2048 reads as "2k".
String _size(int tokens) => tokens < 1024 ? '$tokens' : '${tokens ~/ 1024}k';

// A round step for about [parts] gridlines up to [max]: 1, 2 or 5 × 10^n.
double _niceStep(double max, int parts) {
  final raw = math.max(1e-9, max / parts);
  final magnitude = math.pow(10, (math.log(raw) / math.ln10).floor()).toDouble();
  for (final factor in <double>[1, 2, 5, 10]) {
    if (raw <= factor * magnitude) return factor * magnitude;
  }
  return 10 * magnitude;
}

// Readable first-token times for the log axis, in ms.
const List<double> _msTicks = <double>[50, 100, 200, 500, 1000, 2000, 5000, 10000, 20000, 50000];

String _tokens(num value) => value >= 1000 ? '${(value / 1000).toStringAsFixed(value >= 10000 ? 0 : 1)}k' : '${value.round()}';

/// The models with a streaming measurement, as (name, first-token ms, tokens/s, confidence).
List<({String name, double ttft, double tps, double confidence, Map row})> _streamed(List<Map> measured) => <({String name, double ttft, double tps, double confidence, Map row})>[
  for (final row in measured)
    if (_maybe(row['ttftMs']) != null && _num(row['streamTps']) > 0)
      (name: shortModelName('${row['name']}'), ttft: _num(row['ttftMs']), tps: _num(row['streamTps']), confidence: _num(row['confidence']).clamp(0.0, 1.0), row: row),
];

// ---------------------------------------------------------------------------
// Weekly rhythm

/// A week of hours, shaded by how many of the person's requests fall in each.
class LearnedRhythm extends StatefulWidget {
  const LearnedRhythm({super.key, required this.week});

  /// 168 shares by UTC weekday (0 = Sunday) × 24 + hour.
  final List<double> week;

  @override
  State<LearnedRhythm> createState() => _LearnedRhythmState();
}

class _LearnedRhythmState extends State<LearnedRhythm> {
  (int, int)? _hover;

  // Rows are Monday to Sunday in local time; the data is in UTC.
  double _value(int row, int hour) {
    final offset = DateTime.now().timeZoneOffset.inHours;
    final local = ((row + 1) % 7) * 24 + hour;
    return widget.week[((local - offset) % 168 + 168) % 168];
  }

  String _when(BuildContext context, int row, int hour) {
    final locale = Localizations.localeOf(context).toLanguageTag();
    // 1 January 2024 was a Monday.
    final day = DateFormat.E(locale).format(DateTime(2024, 1, 1 + row));
    return '$day ${hour.toString().padLeft(2, '0')}:00';
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    var peak = (0, 0);
    var max = 0.0;
    for (var row = 0; row < 7; row++) {
      for (var hour = 0; hour < 24; hour++) {
        final value = _value(row, hour);
        if (value > max) {
          max = value;
          peak = (row, hour);
        }
      }
    }
    final now = DateTime.now();
    final current = (now.weekday - 1, now.hour);
    final hover = _hover;
    final status = hover == null ? t.learnedRhythmPeak(_when(context, peak.$1, peak.$2)) : t.learnedRhythmCell(_when(context, hover.$1, hover.$2), _percent(_value(hover.$1, hover.$2)));
    return SectionCard(
      title: t.learnedRhythmTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(t.learnedRhythmHelp, style: TextStyle(fontSize: 12.5, height: 1.4, color: palette.textMuted)),
          const SizedBox(height: 14),
          LayoutBuilder(
            builder: (context, constraints) {
              const labelWidth = 34.0;
              final cell = math.max(9.0, (constraints.maxWidth - labelWidth) / 24);
              // Rows stay tall enough for their day label on a phone.
              final rowHeight = math.max(cell, 16.0);
              final width = labelWidth + cell * 24;
              final height = rowHeight * 7 + 18;
              final grid = MouseRegion(
                onExit: (_) => setState(() => _hover = null),
                onHover: (event) => setState(() => _hover = _cellAt(event.localPosition, labelWidth, cell, rowHeight)),
                child: GestureDetector(
                  onTapDown: (details) => setState(() => _hover = _cellAt(details.localPosition, labelWidth, cell, rowHeight)),
                  child: TweenAnimationBuilder<double>(
                    tween: Tween<double>(begin: 0, end: 1),
                    duration: const Duration(milliseconds: 1100),
                    curve: Curves.easeOutCubic,
                    builder: (context, progress, _) => CustomPaint(
                      size: Size(width, height),
                      painter: _RhythmPainter(
                        value: _value,
                        max: max,
                        progress: progress,
                        cell: cell,
                        rowHeight: rowHeight,
                        labelWidth: labelWidth,
                        palette: palette,
                        dayLabel: (row) => DateFormat.E(Localizations.localeOf(context).toLanguageTag()).format(DateTime(2024, 1, 1 + row)),
                        hover: _hover,
                        current: current,
                      ),
                    ),
                  ),
                ),
              );
              return SingleChildScrollView(scrollDirection: Axis.horizontal, child: grid);
            },
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: AppSpacing.md,
            runSpacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: <Widget>[
              AnimatedSwitcher(
                duration: const Duration(milliseconds: 160),
                child: Text(
                  status,
                  key: ValueKey<String>(status),
                  style: TextStyle(fontSize: 12.5, fontWeight: FontWeight.w500, color: palette.text),
                ),
              ),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: <Widget>[
                  Text(t.learnedRhythmQuiet, style: TextStyle(fontSize: 12, color: palette.textMuted)),
                  const SizedBox(width: 8),
                  Container(
                    width: 72,
                    height: 6,
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(AppRadius.pill),
                      gradient: LinearGradient(colors: <Color>[palette.accent.withValues(alpha: 0.08), palette.accent]),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Text(t.learnedRhythmBusy, style: TextStyle(fontSize: 12, color: palette.textMuted)),
                ],
              ),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: <Widget>[
                  Container(
                    width: 11,
                    height: 11,
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(3),
                      border: Border.all(color: palette.text, width: 1.4),
                    ),
                  ),
                  const SizedBox(width: 6),
                  Text(t.learnedRhythmNow, style: TextStyle(fontSize: 12, color: palette.textMuted)),
                ],
              ),
            ],
          ),
        ],
      ),
    );
  }

  (int, int)? _cellAt(Offset at, double labelWidth, double cell, double rowHeight) {
    final hour = ((at.dx - labelWidth) / cell).floor();
    final row = (at.dy / rowHeight).floor();
    if (hour < 0 || hour > 23 || row < 0 || row > 6) return null;
    return (row, hour);
  }
}

class _RhythmPainter extends CustomPainter {
  _RhythmPainter({
    required this.value,
    required this.max,
    required this.progress,
    required this.cell,
    required this.rowHeight,
    required this.labelWidth,
    required this.palette,
    required this.dayLabel,
    required this.hover,
    required this.current,
  });

  final double Function(int row, int hour) value;
  final double max;
  final double progress;
  final double cell;
  final double rowHeight;
  final double labelWidth;
  final NeoRouterPalette palette;
  final String Function(int row) dayLabel;
  final (int, int)? hover;
  final (int, int) current;

  @override
  void paint(Canvas canvas, Size size) {
    final text = TextPainter(textDirection: TextDirection.ltr);
    void label(String value, Offset at, {bool centered = false}) {
      text.text = TextSpan(
        text: value,
        style: TextStyle(fontSize: 10.5, color: palette.textMuted),
      );
      text.layout();
      text.paint(canvas, centered ? at - Offset(text.width / 2, 0) : at);
    }

    for (var row = 0; row < 7; row++) {
      label(dayLabel(row), Offset(0, row * rowHeight + rowHeight / 2 - 7));
      for (var hour = 0; hour < 24; hour++) {
        // The week washes in from the top left.
        final delay = (row + hour) / 30 * 0.6;
        final shown = ((progress - delay) / 0.4).clamp(0.0, 1.0);
        final share = max <= 0 ? 0.0 : value(row, hour) / max;
        final rect = Rect.fromLTWH(labelWidth + hour * cell + 1, row * rowHeight + 1, cell - 2, rowHeight - 2);
        final fill = Color.alphaBlend(palette.accent.withValues(alpha: (0.06 + 0.9 * math.pow(share, 0.7)) * shown), palette.surfaceRaised);
        canvas.drawRRect(RRect.fromRectAndRadius(rect, const Radius.circular(3)), Paint()..color = fill);
        final isNow = current == (row, hour);
        final isHover = hover == (row, hour);
        if (isNow || isHover) {
          canvas.drawRRect(
            RRect.fromRectAndRadius(rect.inflate(isHover ? 1 : 0), const Radius.circular(3)),
            Paint()
              ..style = PaintingStyle.stroke
              ..strokeWidth = isHover ? 1.8 : 1.4
              ..color = isHover ? palette.accentStrong : palette.text,
          );
        }
      }
    }
    for (var hour = 0; hour < 24; hour += 6) {
      label('${hour.toString().padLeft(2, '0')}:00', Offset(labelWidth + hour * cell, 7 * rowHeight + 4));
    }
  }

  @override
  bool shouldRepaint(_RhythmPainter old) => old.progress != progress || old.hover != hover || old.max != max || old.cell != cell || old.rowHeight != rowHeight || old.current != current;
}

// ---------------------------------------------------------------------------
// Answer race

/// How long a typical request of the person's takes on each measured model:
/// the wait for the first word, then the writing, raced against each other.
class LearnedRace extends StatefulWidget {
  const LearnedRace({super.key, required this.measured, required this.demand});

  final List<Map> measured;
  final Map demand;

  @override
  State<LearnedRace> createState() => _LearnedRaceState();
}

class _LearnedRaceState extends State<LearnedRace> with SingleTickerProviderStateMixin {
  late final AnimationController _race = AnimationController(vsync: this);
  String? _task;

  static const int _shown = 8;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _replay());
  }

  @override
  void dispose() {
    _race.dispose();
    super.dispose();
  }

  double get _answerTokens {
    final ready = widget.demand['ready'] == true;
    if (!ready) return _generalAnswerTokens;
    if (_task != null) {
      for (final row in _maps(widget.demand['byTask'])) {
        if (row['task'] == _task) return math.max(1, _num(row['tokens']));
      }
    }
    final typical = _num(widget.demand['typical']);
    return typical > 0 ? typical : _generalAnswerTokens;
  }

  List<({String name, double ttft, double tps, double confidence, double total})> get _lanes {
    final tokens = _answerTokens;
    final lanes = <({String name, double ttft, double tps, double confidence, double total})>[
      for (final model in _streamed(widget.measured))
        (name: model.name, ttft: model.ttft, tps: model.tps, confidence: model.confidence, total: model.ttft + 1000 * math.max(0, tokens - 1) / model.tps),
    ]..sort((a, b) => a.total.compareTo(b.total));
    return lanes.take(_shown).toList();
  }

  // A race lasts as long as the slowest answer, squeezed into a few seconds.
  void _replay() {
    if (!mounted) return;
    final lanes = _lanes;
    if (lanes.isEmpty) return;
    final slowest = lanes.last.total;
    _race.duration = Duration(milliseconds: (slowest / 4).clamp(900, 2600).round());
    _race.forward(from: 0);
  }

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final lanes = _lanes;
    final tasks = widget.demand['ready'] == true ? _maps(widget.demand['byTask']).take(6).toList() : const <Map>[];
    return SectionCard(
      title: t.learnedRaceTitle,
      trailing: lanes.isEmpty ? null : TextButton.icon(onPressed: _replay, icon: const Icon(Icons.replay_rounded, size: 16), label: Text(t.learnedRaceReplay)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(t.learnedRaceHelp, style: TextStyle(fontSize: 12.5, height: 1.4, color: palette.textMuted)),
          if (lanes.isEmpty) ...<Widget>[const SizedBox(height: 14), Text(t.learnedRaceEmpty, style: TextStyle(fontSize: 13, color: palette.textSoft))] else ...<Widget>[
            const SizedBox(height: 14),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: <Widget>[
                ChoiceChip(
                  label: Text(t.learnedRaceTypical),
                  selected: _task == null,
                  onSelected: (_) {
                    setState(() => _task = null);
                    _replay();
                  },
                ),
                for (final row in tasks)
                  ChoiceChip(
                    label: Text(taskLabel(t, '${row['task']}')),
                    selected: _task == row['task'],
                    onSelected: (_) {
                      setState(() => _task = '${row['task']}');
                      _replay();
                    },
                  ),
              ],
            ),
            const SizedBox(height: 10),
            Text(widget.demand['ready'] == true ? t.learnedRaceTokens(_tokens(_answerTokens)) : t.learnedRaceGuess, style: TextStyle(fontSize: 12, color: palette.textMuted)),
            const SizedBox(height: 14),
            AnimatedBuilder(
              animation: _race,
              builder: (context, _) {
                final slowest = lanes.last.total;
                // The race clock, in the answers' own milliseconds.
                final clock = _race.value * slowest;
                return Column(
                  children: <Widget>[
                    for (final lane in lanes)
                      _Lane(
                        name: lane.name,
                        ttft: lane.ttft,
                        total: lane.total,
                        slowest: slowest,
                        clock: clock,
                        confidence: lane.confidence,
                        detail: t.learnedRaceDetail(formatMs(lane.ttft), lane.tps.toStringAsFixed(lane.tps >= 100 ? 0 : 1), _percent(lane.confidence)),
                      ),
                  ],
                );
              },
            ),
            const SizedBox(height: 8),
            Wrap(
              spacing: AppSpacing.md,
              children: <Widget>[
                _Swatch(color: palette.accent.withValues(alpha: 0.32), label: t.learnedRaceFirstWord),
                _Swatch(color: palette.accent, label: t.learnedRaceWriting),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

class _Lane extends StatelessWidget {
  const _Lane({required this.name, required this.ttft, required this.total, required this.slowest, required this.clock, required this.confidence, required this.detail});

  final String name;
  final double ttft;
  final double total;
  final double slowest;
  final double clock;
  final double confidence;
  final String detail;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    final done = clock >= total;
    final opacity = 0.45 + 0.55 * confidence;
    return Tooltip(
      message: detail,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 5),
        child: Row(
          children: <Widget>[
            SizedBox(
              width: (MediaQuery.sizeOf(context).width * 0.26).clamp(88.0, 150.0),
              child: Text(
                name,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(fontSize: 13, fontWeight: FontWeight.w500, color: palette.text),
              ),
            ),
            Expanded(
              child: LayoutBuilder(
                builder: (context, constraints) {
                  final scale = constraints.maxWidth / math.max(1, slowest);
                  final waited = math.min(clock, ttft) * scale;
                  final written = math.max(0, math.min(clock, total) - ttft) * scale;
                  return Stack(
                    children: <Widget>[
                      Container(
                        height: 12,
                        decoration: BoxDecoration(color: palette.surfaceRaised, borderRadius: BorderRadius.circular(AppRadius.pill)),
                      ),
                      Opacity(
                        opacity: opacity,
                        child: ClipRRect(
                          borderRadius: BorderRadius.circular(AppRadius.pill),
                          child: Row(
                            children: <Widget>[
                              Container(width: waited, height: 12, color: palette.accent.withValues(alpha: 0.32)),
                              Container(width: written.toDouble(), height: 12, color: palette.accent),
                            ],
                          ),
                        ),
                      ),
                    ],
                  );
                },
              ),
            ),
            SizedBox(
              width: 56,
              child: Text(
                formatMs(done ? total : clock),
                textAlign: TextAlign.right,
                style: TextStyle(
                  fontSize: 12.5,
                  fontWeight: done ? FontWeight.w700 : FontWeight.w400,
                  color: done ? palette.text : palette.textMuted,
                  fontFeatures: const <FontFeature>[FontFeature.tabularFigures()],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _Swatch extends StatelessWidget {
  const _Swatch({required this.color, required this.label});

  final Color color;
  final String label;

  @override
  Widget build(BuildContext context) {
    final palette = neoRouterPaletteOf(context);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Container(
          width: 14,
          height: 8,
          decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(AppRadius.pill)),
        ),
        const SizedBox(width: 6),
        Text(label, style: TextStyle(fontSize: 12, color: palette.textMuted)),
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// Forgetting

/// The fading curve every answer follows, with each model at the point its
/// latest answer has reached.
class LearnedMemory extends StatelessWidget {
  const LearnedMemory({super.key, required this.measured, required this.halfLifeHours});

  final List<Map> measured;
  final double halfLifeHours;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final half = halfLifeHours <= 0 ? 24.0 : halfLifeHours;
    final span = half * 4;
    double weight(double hours) => math.pow(0.5, hours / half).toDouble();
    final now = DateTime.now().millisecondsSinceEpoch;
    final dots = <({String name, double hours, double samples, int at})>[
      for (final row in measured)
        if (_num(row['lastAt']) > 0)
          (name: shortModelName('${row['name']}'), hours: math.min(span, math.max(0, (now - _num(row['lastAt'])) / 3600000)), samples: _num(row['samples']), at: _num(row['lastAt']).toInt()),
    ]..sort((a, b) => a.hours.compareTo(b.hours));
    final style = TextStyle(color: palette.textMuted, fontSize: 11.5);
    return SectionCard(
      title: t.learnedMemoryTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(t.learnedMemoryHelp(half.round().toString()), style: TextStyle(fontSize: 12.5, height: 1.4, color: palette.textMuted)),
          const SizedBox(height: 14),
          SizedBox(
            height: 200,
            child: TweenAnimationBuilder<double>(
              tween: Tween<double>(begin: 0, end: 1),
              duration: const Duration(milliseconds: 1000),
              curve: Curves.easeOutCubic,
              builder: (context, progress, _) => LineChart(
                duration: Duration.zero,
                LineChartData(
                  minX: 0,
                  maxX: span,
                  minY: 0,
                  maxY: 1.05,
                  borderData: FlBorderData(show: false),
                  gridData: FlGridData(
                    drawVerticalLine: true,
                    verticalInterval: half,
                    horizontalInterval: 0.25,
                    getDrawingHorizontalLine: (_) => FlLine(color: palette.border, strokeWidth: 1),
                    getDrawingVerticalLine: (_) => FlLine(color: palette.border, strokeWidth: 1, dashArray: <int>[3, 4]),
                  ),
                  titlesData: FlTitlesData(
                    topTitles: const AxisTitles(),
                    rightTitles: const AxisTitles(),
                    leftTitles: AxisTitles(
                      axisNameWidget: Text(t.learnedMemoryWeight, style: style),
                      sideTitles: SideTitles(
                        showTitles: true,
                        interval: 0.5,
                        reservedSize: 40,
                        getTitlesWidget: (value, _) => value > 1 ? const SizedBox.shrink() : Text(_percent(value), style: style),
                      ),
                    ),
                    bottomTitles: AxisTitles(
                      axisNameWidget: Text(t.learnedMemoryAge, style: style),
                      sideTitles: SideTitles(
                        showTitles: true,
                        interval: half,
                        reservedSize: 22,
                        getTitlesWidget: (value, _) => Padding(
                          padding: const EdgeInsets.only(top: 4),
                          child: Text(t.learnedMemoryHours(value.round().toString()), style: style),
                        ),
                      ),
                    ),
                  ),
                  lineTouchData: LineTouchData(
                    touchTooltipData: LineTouchTooltipData(
                      getTooltipColor: (_) => palette.text,
                      getTooltipItems: (spots) => spots.map((spot) {
                        if (spot.barIndex == 0) return null;
                        final dot = dots[spot.spotIndex];
                        return LineTooltipItem(
                          t.learnedMemoryDot(dot.name, formatAgo(t, DateTime.fromMillisecondsSinceEpoch(dot.at)), _percent(weight(dot.hours))),
                          TextStyle(color: palette.scaffold, fontSize: 12),
                        );
                      }).toList(),
                    ),
                  ),
                  lineBarsData: <LineChartBarData>[
                    LineChartBarData(
                      spots: <FlSpot>[for (var hour = 0.0; hour <= span * progress + 0.001; hour += span / 48) FlSpot(hour, weight(hour))],
                      isCurved: true,
                      color: palette.accent,
                      barWidth: 2,
                      dotData: const FlDotData(show: false),
                      belowBarData: BarAreaData(
                        show: true,
                        gradient: LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter, colors: <Color>[palette.accent.withValues(alpha: 0.16), palette.accent.withValues(alpha: 0)]),
                      ),
                    ),
                    if (dots.isNotEmpty)
                      LineChartBarData(
                        spots: <FlSpot>[for (final dot in dots) FlSpot(dot.hours, weight(dot.hours))],
                        barWidth: 0,
                        color: Colors.transparent,
                        dotData: FlDotData(
                          getDotPainter: (spot, _, _, index) =>
                              FlDotCirclePainter(radius: (3 + math.log(1 + dots[index].samples) * 1.1).clamp(3, 9) * progress, color: palette.surface, strokeColor: palette.text, strokeWidth: 1.6),
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Advanced

/// The raw numbers, folded away until asked for.
class LearnedAdvanced extends StatefulWidget {
  const LearnedAdvanced({super.key, required this.data});

  final Map<String, dynamic> data;

  @override
  State<LearnedAdvanced> createState() => _LearnedAdvancedState();
}

class _LearnedAdvancedState extends State<LearnedAdvanced> {
  bool _open = false;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final measured = _maps(widget.data['measured']);
    final demand = (widget.data['demand'] as Map?) ?? const <String, Object?>{};
    final memory = (widget.data['memory'] as Map?) ?? const <String, Object?>{};
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        AppCard(
          padding: EdgeInsets.zero,
          child: InkWell(
            borderRadius: BorderRadius.circular(AppRadius.card),
            onTap: () => setState(() => _open = !_open),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 14),
              child: Row(
                children: <Widget>[
                  Icon(Icons.tune_rounded, size: 18, color: palette.textSoft),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text(
                          t.learnedAdvancedTitle,
                          style: TextStyle(fontSize: 14, fontWeight: FontWeight.w600, color: palette.text),
                        ),
                        Text(t.learnedAdvancedHint, style: TextStyle(fontSize: 12, color: palette.textMuted)),
                      ],
                    ),
                  ),
                  AnimatedRotation(
                    turns: _open ? 0.5 : 0,
                    duration: const Duration(milliseconds: 200),
                    child: Icon(Icons.expand_more_rounded, color: palette.textMuted),
                  ),
                ],
              ),
            ),
          ),
        ),
        AnimatedSize(
          duration: const Duration(milliseconds: 260),
          curve: Curves.easeOutCubic,
          alignment: Alignment.topCenter,
          child: !_open
              ? const SizedBox(width: double.infinity)
              : Padding(
                  padding: const EdgeInsets.only(top: 20),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: <Widget>[
                      if (_streamed(measured).isNotEmpty) ...<Widget>[_SpeedMap(measured: measured), const SizedBox(height: 28)],
                      if (_HourSpeed.withHours(measured).isNotEmpty) ...<Widget>[_HourSpeed(models: _HourSpeed.withHours(measured)), const SizedBox(height: 28)],
                      if (_maps(demand['bySize']).isNotEmpty) ...<Widget>[_ForecastGrid(demand: demand, prior: _num(memory['priorSamples'])), const SizedBox(height: 28)],
                      if (measured.isNotEmpty) ...<Widget>[_ModelTable(measured: measured), const SizedBox(height: 28)],
                      if (memory.isNotEmpty) _MemorySettings(memory: memory),
                    ],
                  ),
                ),
        ),
      ],
    );
  }
}

/// First-token time against writing speed, one dot per model.
class _SpeedMap extends StatelessWidget {
  const _SpeedMap({required this.measured});

  final List<Map> measured;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final models = _streamed(measured);
    final style = TextStyle(color: palette.textMuted, fontSize: 11.5);
    // Log scale for the wait: 100 ms and 10 s should both be readable.
    double x(double ms) => math.log(math.max(50, ms)) / math.ln10;
    // The axis starts and ends on readable times, so its edge labels are too.
    final fastest = models.map((m) => m.ttft).reduce(math.min) * 0.85;
    final slowest = models.map((m) => m.ttft).reduce(math.max) * 1.15;
    final minX = x(_msTicks.lastWhere((ms) => ms <= fastest, orElse: () => _msTicks.first));
    final maxX = x(_msTicks.firstWhere((ms) => ms >= slowest, orElse: () => _msTicks.last));
    final yStep = _niceStep(models.map((m) => m.tps).reduce(math.max) * 1.1, 4);
    final maxY = (models.map((m) => m.tps).reduce(math.max) * 1.1 / yStep).ceil() * yStep;
    bool tick(double value) => _msTicks.any((ms) => (x(ms) - value).abs() < 0.026);
    return SectionCard(
      title: t.learnedSpeedMapTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(t.learnedSpeedMapHelp, style: TextStyle(fontSize: 12.5, height: 1.4, color: palette.textMuted)),
          const SizedBox(height: 14),
          SizedBox(
            height: 240,
            child: ScatterChart(
              ScatterChartData(
                minX: minX,
                maxX: maxX,
                minY: 0,
                maxY: maxY,
                borderData: FlBorderData(show: false),
                gridData: FlGridData(
                  horizontalInterval: yStep,
                  verticalInterval: 0.05,
                  checkToShowVerticalLine: tick,
                  getDrawingHorizontalLine: (_) => FlLine(color: palette.border, strokeWidth: 1),
                  getDrawingVerticalLine: (_) => FlLine(color: palette.border, strokeWidth: 1, dashArray: <int>[3, 4]),
                ),
                titlesData: FlTitlesData(
                  topTitles: const AxisTitles(),
                  rightTitles: const AxisTitles(),
                  leftTitles: AxisTitles(
                    axisNameWidget: Text(t.learnedSpeedMapY, style: style),
                    sideTitles: SideTitles(
                      showTitles: true,
                      reservedSize: 40,
                      interval: yStep,
                      getTitlesWidget: (value, _) => Text('${value.round()}', style: style),
                    ),
                  ),
                  bottomTitles: AxisTitles(
                    axisNameWidget: Text(t.learnedSpeedMapX, style: style),
                    sideTitles: SideTitles(
                      showTitles: true,
                      reservedSize: 22,
                      interval: 0.05,
                      getTitlesWidget: (value, _) {
                        if (!tick(value)) return const SizedBox.shrink();
                        final ms = _msTicks.firstWhere((ms) => (x(ms) - value).abs() < 0.026);
                        return Padding(
                          padding: const EdgeInsets.only(top: 4),
                          child: Text(formatMs(ms), style: style),
                        );
                      },
                    ),
                  ),
                ),
                scatterTouchData: ScatterTouchData(
                  touchTooltipData: ScatterTouchTooltipData(
                    getTooltipColor: (_) => palette.text,
                    getTooltipItems: (spot) {
                      final index = models.indexWhere((m) => (x(m.ttft) - spot.x).abs() < 1e-9 && (m.tps - spot.y).abs() < 1e-9);
                      if (index < 0) return null;
                      final model = models[index];
                      return ScatterTooltipItem(
                        '${model.name}\n${formatMs(model.ttft)} · ${model.tps.toStringAsFixed(1)} tok/s · ${_percent(model.confidence)}',
                        textStyle: TextStyle(color: palette.scaffold, fontSize: 12),
                      );
                    },
                  ),
                ),
                scatterSpots: <ScatterSpot>[
                  for (final model in models)
                    ScatterSpot(
                      x(model.ttft),
                      model.tps,
                      dotPainter: FlDotCirclePainter(
                        radius: (4 + math.log(1 + _num(model.row['streamSamples'])) * 1.6).clamp(4, 13),
                        color: palette.accent.withValues(alpha: 0.25 + 0.6 * model.confidence),
                        strokeColor: palette.accentStrong,
                        strokeWidth: 1,
                      ),
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Expected answer tokens by kind of work and prompt size.
class _ForecastGrid extends StatelessWidget {
  const _ForecastGrid({required this.demand, required this.prior});

  final Map demand;
  final double prior;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final bySize = _maps(demand['bySize']);
    final sizes = bySize.map((row) => _num(row['size']).toInt()).toList();
    final tasks = _maps(demand['byTask']).take(8).map((row) => '${row['task']}').toList();
    final cells = <String, Map>{for (final row in _maps(demand['groups'])) '${row['task']}|${_num(row['size']).toInt()}': row};
    final any = <int, Map>{for (final row in bySize) _num(row['size']).toInt(): row};
    final strength = prior <= 0 ? 10.0 : prior;
    Widget cell(Map? row) {
      if (row == null) {
        return Center(
          child: Container(
            width: 4,
            height: 4,
            decoration: BoxDecoration(color: palette.border, shape: BoxShape.circle),
          ),
        );
      }
      final weight = _num(row['weight']);
      final sure = weight / (weight + strength);
      final fill = palette.accent.withValues(alpha: 0.06 + 0.7 * sure);
      final ink = Color.alphaBlend(fill, palette.surface).computeLuminance() > 0.3 ? const Color(0xFF171F1A) : palette.text;
      return Tooltip(
        message: t.learnedForecastCell(_tokens(_num(row['tokens'])), weight.toStringAsFixed(1)),
        child: Container(
          margin: const EdgeInsets.all(2),
          alignment: Alignment.center,
          decoration: BoxDecoration(color: fill, borderRadius: BorderRadius.circular(AppRadius.tag)),
          child: Text(
            _tokens(_num(row['tokens'])),
            style: TextStyle(fontSize: 12, fontWeight: FontWeight.w500, color: ink),
          ),
        ),
      );
    }

    return SectionCard(
      title: t.learnedForecastTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(t.learnedForecastHelp, style: TextStyle(fontSize: 12.5, height: 1.4, color: palette.textMuted)),
          const SizedBox(height: 12),
          LayoutBuilder(
            builder: (context, constraints) {
              const labelWidth = 120.0;
              final width = math.max(58.0, (constraints.maxWidth - labelWidth) / math.max(1, sizes.length));
              Widget row(String label, Map? Function(int size) at, {bool strong = false}) => Row(
                children: <Widget>[
                  SizedBox(
                    width: labelWidth,
                    child: Text(
                      label,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(fontSize: 13, fontWeight: strong ? FontWeight.w600 : FontWeight.w500, color: palette.text),
                    ),
                  ),
                  for (final size in sizes) SizedBox(width: width, height: 38, child: cell(at(size))),
                ],
              );
              return SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Row(
                      children: <Widget>[
                        SizedBox(
                          width: labelWidth,
                          child: Text(t.learnedForecastPrompt, style: TextStyle(fontSize: 11.5, color: palette.textMuted)),
                        ),
                        for (final size in sizes)
                          SizedBox(
                            width: width,
                            child: Text(
                              t.learnedForecastUpTo(_size(1 << size)),
                              textAlign: TextAlign.center,
                              style: TextStyle(fontSize: 11.5, color: palette.textSoft),
                            ),
                          ),
                      ],
                    ),
                    const SizedBox(height: 6),
                    row(t.learnedForecastAny, (size) => any[size], strong: true),
                    for (final task in tasks) row(taskLabel(t, task), (size) => cells['$task|$size']),
                  ],
                ),
              );
            },
          ),
          const SizedBox(height: 10),
          Text(t.learnedForecastFooter(_num(demand['samples']).toStringAsFixed(1), _percent(_num(demand['confidence']))), style: TextStyle(fontSize: 12, color: palette.textMuted)),
        ],
      ),
    );
  }
}

/// Everything measured per model, as a table.
class _ModelTable extends StatelessWidget {
  const _ModelTable({required this.measured});

  final List<Map> measured;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final head = TextStyle(fontSize: 11.5, fontWeight: FontWeight.w600, color: palette.textMuted);
    final body = TextStyle(fontSize: 12.5, color: palette.text, fontFeatures: const <FontFeature>[FontFeature.tabularFigures()]);
    TableRow line(List<Widget> cells, {bool header = false}) => TableRow(
      decoration: header
          ? BoxDecoration(
              border: Border(bottom: BorderSide(color: palette.border)),
            )
          : null,
      children: <Widget>[for (final cell in cells) Padding(padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 9), child: cell)],
    );
    Widget right(String value, [TextStyle? style]) => Text(value, textAlign: TextAlign.right, style: style ?? body);
    return SectionCard(
      title: t.learnedTableTitle,
      padding: const EdgeInsets.symmetric(vertical: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.symmetric(horizontal: 10),
            child: Table(
              defaultColumnWidth: const IntrinsicColumnWidth(),
              defaultVerticalAlignment: TableCellVerticalAlignment.middle,
              children: <TableRow>[
                line(<Widget>[
                  Text(t.learnedColModel, style: head),
                  right(t.learnedColAnswers, head),
                  right(t.learnedColWorked, head),
                  right(t.learnedColLatency, head),
                  right(t.learnedColFirst, head),
                  right(t.learnedColTps, head),
                  right(t.learnedColSure, head),
                  right(t.learnedColLast, head),
                ], header: true),
                for (final row in measured)
                  line(<Widget>[
                    ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: 220),
                      child: Tooltip(
                        message: '${row['model']}',
                        child: Text(
                          shortModelName('${row['name']}'),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: body.copyWith(fontWeight: FontWeight.w500),
                        ),
                      ),
                    ),
                    right((_num(row['successes']) + _num(row['failures'])).toStringAsFixed(1)),
                    right(_maybe(row['reliability']) == null ? '—' : _percent(_num(row['reliability']))),
                    right(formatMs(_maybe(row['latencyMs']))),
                    right(formatMs(_maybe(row['ttftMs']))),
                    right(_maybe(row['streamTps']) == null ? '—' : _num(row['streamTps']).toStringAsFixed(1)),
                    right(_maybe(row['ttftMs']) == null ? '—' : _percent(_num(row['confidence']))),
                    right(_num(row['lastAt']) > 0 ? formatAgo(t, DateTime.fromMillisecondsSinceEpoch(_num(row['lastAt']).toInt())) : '—', body.copyWith(color: palette.textMuted)),
                  ]),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 6, 20, 4),
            child: Text(t.learnedTableHint, style: TextStyle(fontSize: 12, color: palette.textMuted)),
          ),
        ],
      ),
    );
  }
}

class _MemorySettings extends StatelessWidget {
  const _MemorySettings({required this.memory});

  final Map memory;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    String number(Object? value) {
      final v = _num(value);
      return v == v.roundToDouble() ? '${v.round()}' : v.toStringAsFixed(1);
    }

    final rows = <(String, String)>[
      (t.learnedSetOutcome, t.learnedMemoryHours(number(memory['outcomeHalfLifeHours']))),
      (t.learnedSetPenalty, t.learnedMinutes(number(memory['penaltyHalfLifeMinutes']))),
      (t.learnedSetWindow, t.learnedDays(number(memory['demandWindowDays']))),
      (t.learnedSetDemandHalf, t.learnedDays(number(memory['demandHalfLifeDays']))),
      (t.learnedSetPrior, number(memory['priorSamples'])),
      (t.learnedSetMin, number(memory['minSamples'])),
      (t.learnedSetBlend, _percent(_num(memory['rhythmBlend']))),
      if (_num(memory['hourHalfLifeDays']) > 0) (t.learnedSetHourHalf, t.learnedDays(number(memory['hourHalfLifeDays']))),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SettingsHeading(title: t.learnedSettingsTitle),
        SettingsCardList(
          children: <Widget>[
            for (final (label, value) in rows)
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
                child: Row(
                  children: <Widget>[
                    Expanded(
                      child: Text(label, style: TextStyle(fontSize: 13.5, color: palette.text)),
                    ),
                    const SizedBox(width: AppSpacing.sm),
                    Text(
                      value,
                      style: TextStyle(fontSize: 13.5, fontWeight: FontWeight.w600, color: palette.text),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// Worth the price

/// How much better a pricier model has to be before routing pays for it.
class LearnedValue extends StatelessWidget {
  const LearnedValue({super.key, required this.memory});

  final Map memory;

  static bool canShow(Map memory) => _num(memory['valuePerDoubling']) > 0 && _num(memory['valueBarMax']) > 0;

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final similar = _num(memory['valueSimilar']);
    final perDoubling = _num(memory['valuePerDoubling']);
    final most = _num(memory['valueBarMax']);
    double bar(double ratio) => math.min(most, similar + perDoubling * math.log(ratio) / math.ln2);
    final rows = <(String, double)>[
      for (final ratio in <int>[2, 5, 10]) (t.learnedValuePrice('$ratio'), bar(ratio.toDouble())),
      (t.learnedValueFree, most),
    ];
    return SectionCard(
      title: t.learnedValueTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(t.learnedValueHelp, style: TextStyle(fontSize: 12.5, height: 1.4, color: palette.textMuted)),
          const SizedBox(height: 16),
          LayoutBuilder(
            builder: (context, constraints) {
              final labelWidth = (constraints.maxWidth * 0.32).clamp(110.0, 180.0);
              return TweenAnimationBuilder<double>(
                tween: Tween<double>(begin: 0, end: 1),
                duration: const Duration(milliseconds: 700),
                curve: Curves.easeOutCubic,
                builder: (context, grow, _) => Column(
                  children: <Widget>[
                    for (final (index, (label, value)) in rows.indexed)
                      Padding(
                        padding: EdgeInsets.only(top: index == 0 ? 0 : 10),
                        child: Row(
                          children: <Widget>[
                            SizedBox(
                              width: labelWidth,
                              child: Text(label, style: TextStyle(fontSize: 13, color: palette.text)),
                            ),
                            Expanded(
                              child: Container(
                                height: 10,
                                decoration: BoxDecoration(color: palette.text.withValues(alpha: 0.07), borderRadius: BorderRadius.circular(5)),
                                alignment: Alignment.centerLeft,
                                child: FractionallySizedBox(
                                  heightFactor: 1,
                                  widthFactor: (value / most * grow).clamp(0.0, 1.0),
                                  child: Container(
                                    decoration: BoxDecoration(
                                      color: palette.accent.withValues(alpha: 0.35 + 0.65 * value / most),
                                      borderRadius: BorderRadius.circular(5),
                                    ),
                                  ),
                                ),
                              ),
                            ),
                            SizedBox(
                              width: 92,
                              child: Text(
                                t.learnedValueNeeds(_percent(value)),
                                textAlign: TextAlign.right,
                                style: TextStyle(fontSize: 13, fontWeight: FontWeight.w600, color: palette.text),
                              ),
                            ),
                          ],
                        ),
                      ),
                  ],
                ),
              );
            },
          ),
          const SizedBox(height: 14),
          Text(t.learnedValueStyle, style: TextStyle(fontSize: 12, color: palette.textMuted)),
        ],
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Speed by hour

/// Each model's usual speed at each hour of the local day, against its own
/// average.
class _HourSpeed extends StatelessWidget {
  const _HourSpeed({required this.models});

  final List<Map> models;

  static List<Map> withHours(List<Map> measured) => measured.where((row) => row['speedByHour'] is List && (row['speedByHour'] as List).length == 24).take(8).toList();

  @override
  Widget build(BuildContext context) {
    final t = AppL10n.of(context);
    final palette = neoRouterPaletteOf(context);
    final now = DateTime.now();
    final offset = (now.timeZoneOffset.inMinutes / 60).round();
    final hourFormat = DateFormat.j(Localizations.localeOf(context).toString());
    String hourLabel(int hour) => hourFormat.format(DateTime(2000, 1, 1, hour));
    double factor(Map row, int localHour) => _num((row['speedByHour'] as List)[((localHour - offset) % 24 + 24) % 24]);
    String change(double value) {
      final percent = _percent((value - 1).abs());
      if ((value - 1).abs() < 0.03) return t.learnedHoursUsual;
      return value > 1 ? t.learnedHoursFasterBy(percent) : t.learnedHoursSlowerBy(percent);
    }

    Color fill(double value) {
      // A third faster or slower is full strength.
      final strength = (math.log(math.max(0.01, value)).abs() / math.log(1.35)).clamp(0.0, 1.0);
      return value >= 1 ? palette.accent.withValues(alpha: 0.05 + 0.8 * strength) : palette.textMuted.withValues(alpha: 0.05 + 0.45 * strength);
    }

    Widget swatch(Color color, String label) => Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Container(
          width: 12,
          height: 12,
          decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(3)),
        ),
        const SizedBox(width: 6),
        Text(label, style: TextStyle(fontSize: 11.5, color: palette.textSoft)),
      ],
    );

    return SectionCard(
      title: t.learnedHoursTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(t.learnedHoursHelp, style: TextStyle(fontSize: 12.5, height: 1.4, color: palette.textMuted)),
          const SizedBox(height: 14),
          LayoutBuilder(
            builder: (context, constraints) {
              final labelWidth = (constraints.maxWidth * 0.24).clamp(88.0, 150.0);
              final cell = math.max(11.0, (constraints.maxWidth - labelWidth) / 24);
              return SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Row(
                      children: <Widget>[
                        SizedBox(width: labelWidth),
                        for (var hour = 0; hour < 24; hour += 6)
                          SizedBox(
                            width: cell * 6,
                            child: Text(hourLabel(hour), style: TextStyle(fontSize: 11, color: palette.textMuted)),
                          ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    for (final row in models)
                      Row(
                        children: <Widget>[
                          SizedBox(
                            width: labelWidth,
                            child: Text(
                              shortModelName('${row['name']}'),
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: TextStyle(fontSize: 12.5, color: palette.text),
                            ),
                          ),
                          for (var hour = 0; hour < 24; hour++)
                            Tooltip(
                              message: t.learnedHoursCell(shortModelName('${row['name']}'), hourLabel(hour), change(factor(row, hour))),
                              child: Container(
                                width: cell,
                                height: 22,
                                padding: const EdgeInsets.all(1.5),
                                child: DecoratedBox(
                                  decoration: BoxDecoration(
                                    color: fill(factor(row, hour)),
                                    borderRadius: BorderRadius.circular(3),
                                    border: hour == now.hour ? Border.all(color: palette.text.withValues(alpha: 0.7), width: 1.2) : null,
                                  ),
                                ),
                              ),
                            ),
                        ],
                      ),
                  ],
                ),
              );
            },
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 16,
            runSpacing: 6,
            children: <Widget>[
              swatch(palette.accent.withValues(alpha: 0.75), t.learnedHoursFaster),
              swatch(palette.textMuted.withValues(alpha: 0.45), t.learnedHoursSlower),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: <Widget>[
                  Container(
                    width: 12,
                    height: 12,
                    decoration: BoxDecoration(
                      border: Border.all(color: palette.text.withValues(alpha: 0.7), width: 1.2),
                      borderRadius: BorderRadius.circular(3),
                    ),
                  ),
                  const SizedBox(width: 6),
                  Text(t.learnedHoursNow, style: TextStyle(fontSize: 11.5, color: palette.textSoft)),
                ],
              ),
            ],
          ),
        ],
      ),
    );
  }
}
