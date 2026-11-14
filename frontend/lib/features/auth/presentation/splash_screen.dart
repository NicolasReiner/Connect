import 'package:flutter/material.dart';

import '../../../core/config/app_config.dart';

class SplashScreen extends StatelessWidget {
  const SplashScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: AppConfig.iconLg,
              height: AppConfig.iconLg,
              decoration: BoxDecoration(
                color: Theme.of(context).colorScheme.primary,
                borderRadius: BorderRadius.circular(AppConfig.radiusMd),
              ),
              child: const Icon(
                Icons.handshake_outlined,
                color: AppConfig.surface,
                size: AppConfig.iconMd,
              ),
            ),
            const SizedBox(height: AppConfig.spaceMd),
            Text(
              AppConfig.platformName,
              style: Theme.of(context).textTheme.headlineMedium,
            ),
            const SizedBox(height: AppConfig.spaceSm),
            Text(
              AppConfig.platformTagline,
              style: Theme.of(context).textTheme.bodyMedium,
            ),
            const SizedBox(height: AppConfig.spaceLg),
            const CircularProgressIndicator(),
          ],
        ),
      ),
    );
  }
}
