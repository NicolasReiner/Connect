import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'core/config/app_config.dart';
import 'routes/app_router.dart';

class ConnectApp extends ConsumerWidget {
  const ConnectApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final router = ref.watch(routerProvider);
    return MaterialApp.router(
      title: AppConfig.platformName,
      debugShowCheckedModeBanner: false,
      theme: AppConfig.buildTheme(Brightness.light),
      darkTheme: AppConfig.buildTheme(Brightness.dark),
      themeMode: ThemeMode.light,
      locale: const Locale(AppConfig.languageCode),
      supportedLocales: const [Locale(AppConfig.languageCode)],
      localizationsDelegates: const [
        GlobalMaterialLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
      ],
      routerConfig: router,
    );
  }
}
