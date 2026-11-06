import 'package:flutter/material.dart';

import '../../core/config/app_config.dart';

class OnboardingScaffold extends StatelessWidget {
  const OnboardingScaffold({
    super.key,
    required this.title,
    required this.subtitle,
    required this.step,
    required this.child,
    this.actions,
    this.onBack,
  });

  final String title;
  final String subtitle;
  final int step;
  final Widget child;
  final Widget? actions;
  final VoidCallback? onBack;

  static const _steps = [
    AppConfig.onboardingProgressProfile,
    AppConfig.onboardingProgressSkills,
    AppConfig.onboardingProgressConsent,
    AppConfig.onboardingProgressNetwork,
  ];

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        automaticallyImplyLeading: onBack != null,
        leading: onBack == null
            ? null
            : IconButton(
                tooltip: AppConfig.actionBack,
                icon: const Icon(Icons.arrow_back),
                onPressed: onBack,
              ),
        title: Text(AppConfig.platformName),
      ),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppConfig.spaceLg),
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 560),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _Progress(step: step),
                  const SizedBox(height: AppConfig.spaceLg),
                  Text(title, style: Theme.of(context).textTheme.headlineSmall),
                  const SizedBox(height: AppConfig.spaceSm),
                  Text(subtitle, style: Theme.of(context).textTheme.bodyMedium),
                  const SizedBox(height: AppConfig.spaceLg),
                  child,
                  if (actions != null) ...[
                    const SizedBox(height: AppConfig.spaceLg),
                    actions!,
                  ],
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _Progress extends StatelessWidget {
  const _Progress({required this.step});

  final int step;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ClipRRect(
          borderRadius: BorderRadius.circular(AppConfig.radiusSm),
          child: LinearProgressIndicator(
            value: (step + 1) / OnboardingScaffold._steps.length,
            minHeight: AppConfig.spaceSm,
          ),
        ),
        const SizedBox(height: AppConfig.spaceSm),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            for (
              var index = 0;
              index < OnboardingScaffold._steps.length;
              index++
            )
              Text(
                OnboardingScaffold._steps[index],
                style: Theme.of(context).textTheme.labelSmall?.copyWith(
                  color: index <= step
                      ? Theme.of(context).colorScheme.primary
                      : AppConfig.textSecondary,
                  fontWeight: index == step ? FontWeight.w700 : FontWeight.w400,
                ),
              ),
          ],
        ),
      ],
    );
  }
}
