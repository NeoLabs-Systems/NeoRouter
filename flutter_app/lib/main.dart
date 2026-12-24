import 'package:material_ui/material_ui.dart';
import 'package:cupertino_ui/cupertino_ui.dart' show GlobalCupertinoLocalizations;
import 'package:flutter_localizations/flutter_localizations.dart' show GlobalWidgetsLocalizations;
import 'package:google_fonts/google_fonts.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoBootSplash, NeoFestiveOverlay, NeoForcePasswordChangeScreen, NeoHomeBanner;

import 'l10n/gen/app_localizations.dart';
import 'main_auth.dart';
import 'main_connect.dart';
import 'main_controller.dart';
import 'main_qr_approve.dart';
import 'main_shell.dart';
import 'main_theme.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  GoogleFonts.config.allowRuntimeFetching = false;
  runApp(const NeoRouterApp());
}

class NeoRouterApp extends StatefulWidget {
  const NeoRouterApp({super.key});

  @override
  State<NeoRouterApp> createState() => _NeoRouterAppState();
}

class _NeoRouterAppState extends State<NeoRouterApp> {
  final NeoRouterController _controller = NeoRouterController();

  @override
  void initState() {
    super.initState();
    _controller.bootstrap();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: _controller,
      builder: (context, _) => MaterialApp(
        title: 'NeoRouter',
        debugShowCheckedModeBanner: false,
        themeMode: _controller.themeMode,
        theme: buildNeoRouterTheme(Brightness.light),
        darkTheme: buildNeoRouterTheme(Brightness.dark),
        locale: _controller.locale,
        supportedLocales: AppL10n.supportedLocales,
        localizationsDelegates: const <LocalizationsDelegate<Object>>[
          AppL10n.delegate,
          GlobalMaterialLocalizations.delegate,
          GlobalWidgetsLocalizations.delegate,
          GlobalCupertinoLocalizations.delegate,
        ],
        // Signed-in visitors of the landing page are sent here; offer the way back.
        builder: (context, child) => NeoFestiveOverlay(
          controller: _controller.festive,
          child: NeoHomeBanner(
            ready: !_controller.bootstrapping && _controller.hasUser,
            child: child!,
          ),
        ),
        home: _controller.bootstrapping
            ? const Scaffold(body: NeoBootSplash(product: 'NeoRouter'))
            : _controller.hasUser
                ? (_controller.user!.mustChangePassword
                    ? NeoForcePasswordChangeScreen(
                        username: _controller.user!.username,
                        onSignOut: _controller.logout,
                        onSubmit: (current, next) async {
                          try {
                            await _controller.api.changePassword(current, next);
                            await _controller.logout();
                            return null;
                          } catch (error) {
                            return '$error';
                          }
                        },
                      )
                    : _controller.pendingQrApproval != null
                        ? QrApproveScreen(controller: _controller)
                        : _controller.pendingConnect != null
                            ? ConnectAppScreen(controller: _controller)
                            : NeoRouterShell(controller: _controller))
                : NeoRouterAuthScreen(controller: _controller),
      ),
    );
  }
}
