import 'dart:async';
import 'dart:typed_data';

/// No-op stub of [web_media.dart] for non-web targets (e.g. VM widget tests).
class AudioHandle {
  final Completer<void> done = Completer<void>()..complete();
  void stop() {}
}

AudioHandle playAudio(Uint8List bytes, String mime) => AudioHandle();
