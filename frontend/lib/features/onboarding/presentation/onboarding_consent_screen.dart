import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/account_models.dart';
import '../../../shared/onboarding_scaffold.dart';
import '../../../shared/widgets.dart';

class OnboardingConsentScreen extends ConsumerWidget {
  const OnboardingConsentScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final overview = ref.watch(consentsProvider);
    return AsyncValueWidget<ConsentOverview>(
      value: overview,
      onRetry: () => ref.invalidate(consentsProvider),
      builder: (data) => _ConsentForm(overview: data),
    );
  }
}

class _ConsentForm extends ConsumerStatefulWidget {
  const _ConsentForm({required this.overview});

  final ConsentOverview overview;

  @override
  ConsumerState<_ConsentForm> createState() => _ConsentFormState();
}

class _ConsentFormState extends ConsumerState<_ConsentForm> {
  late final Map<String, bool> _active = {
    for (final consent in widget.overview.items) consent.type: consent.active,
  };
  String? _busyType;

  bool get _requiredGranted =>
      Consent.requiredTypes.every((type) => _active[type] == true);

  Future<void> _toggle(Consent consent, bool value) async {
    setState(() {
      _busyType = consent.type;
      _active[consent.type] = value;
    });
    final repository = ref.read(consentRepositoryProvider);
    try {
      if (value) {
        await repository.grant(consent.type);
      } else {
        await repository.revoke(consent.type);
      }
      ref.invalidate(consentsProvider);
      if (mounted) showMessage(context, AppConfig.consentUpdated);
    } on ApiException catch (error) {
      if (mounted) {
        setState(() => _active[consent.type] = !value);
        showMessage(context, error.message, isError: true);
      }
    } finally {
      if (mounted) setState(() => _busyType = null);
    }
  }

  void _showPrivacy() {
    showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text(AppConfig.consentPrivacyTitle),
        content: const SingleChildScrollView(
          child: Text(AppConfig.consentPrivacyBody),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text(AppConfig.actionClose),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return OnboardingScaffold(
      title: AppConfig.onboardingConsentTitle,
      subtitle: AppConfig.onboardingConsentSubtitle,
      step: 2,
      onBack: () => context.go('/onboarding/skills'),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final consent in widget.overview.items) ...[
            SectionCard(
              child: CheckboxListTile(
                contentPadding: EdgeInsets.zero,
                value: _active[consent.type] ?? false,
                onChanged: _busyType == null
                    ? (value) => _toggle(consent, value ?? false)
                    : null,
                title: Row(
                  children: [
                    Expanded(child: Text(AppConfig.consentLabel(consent.type))),
                    const SizedBox(width: AppConfig.spaceSm),
                    StatusChip(
                      status: consent.required ? 'PENDING' : 'accepted',
                      label: consent.required
                          ? AppConfig.consentRequiredBadge
                          : AppConfig.consentOptionalBadge,
                    ),
                  ],
                ),
                subtitle: Padding(
                  padding: const EdgeInsets.only(top: AppConfig.spaceXs),
                  child: Text(AppConfig.consentDescription(consent.type)),
                ),
                secondary: _busyType == consent.type
                    ? const SizedBox(
                        width: AppConfig.iconSm,
                        height: AppConfig.iconSm,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : null,
              ),
            ),
            const SizedBox(height: AppConfig.spaceMd),
          ],
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              onPressed: _showPrivacy,
              icon: const Icon(Icons.privacy_tip_outlined),
              label: const Text(AppConfig.consentPrivacyLink),
            ),
          ),
          const SizedBox(height: AppConfig.spaceSm),
          if (!_requiredGranted)
            Container(
              padding: const EdgeInsets.all(AppConfig.spaceMd),
              decoration: BoxDecoration(
                color: Theme.of(context).colorScheme.errorContainer,
                borderRadius: BorderRadius.circular(AppConfig.radiusMd),
              ),
              child: Text(
                AppConfig.consentRequiredMissing,
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                  color: Theme.of(context).colorScheme.onErrorContainer,
                ),
              ),
            ),
          const SizedBox(height: AppConfig.spaceSm),
          Text(
            AppConfig.consentNote,
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: AppConfig.spaceLg),
          FilledButton(
            onPressed: _requiredGranted && _busyType == null
                ? () => context.go('/onboarding/network')
                : null,
            child: const Text(AppConfig.actionNext),
          ),
        ],
      ),
    );
  }
}
