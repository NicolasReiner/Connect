import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/account_models.dart';
import '../../../shared/widgets.dart';

class SettingsScreen extends ConsumerStatefulWidget {
  const SettingsScreen({super.key});

  @override
  ConsumerState<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends ConsumerState<SettingsScreen> {
  bool _busy = false;

  Future<void> _export() async {
    setState(() => _busy = true);
    try {
      final data = await ref.read(privacyRepositoryProvider).exportData();
      if (!mounted) return;
      final encoded = const JsonEncoder.withIndent('  ').convert(data);
      await showDialog<void>(
        context: context,
        builder: (context) => AlertDialog(
          title: const Text(AppConfig.settingsExportTitle),
          content: SizedBox(
            width: 560,
            child: SingleChildScrollView(child: SelectableText(encoded)),
          ),
          actions: [
            TextButton(
              onPressed: () async {
                await Clipboard.setData(ClipboardData(text: encoded));
                if (context.mounted) Navigator.of(context).pop();
              },
              child: const Text(AppConfig.actionCopy),
            ),
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: const Text(AppConfig.actionClose),
            ),
          ],
        ),
      );
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _logout() async {
    final confirmed = await showConfirmDialog(
      context,
      title: AppConfig.actionLogout,
      body: AppConfig.settingsLogoutConfirm,
      confirmLabel: AppConfig.actionLogout,
    );
    if (!confirmed) return;
    await ref.read(sessionProvider.notifier).logout();
    if (mounted) context.go('/login');
  }

  Future<void> _deleteAccount() async {
    final confirmed = await showConfirmDialog(
      context,
      title: AppConfig.settingsDeleteTitle,
      body: AppConfig.settingsDeleteBody,
      confirmLabel: AppConfig.settingsDeleteConfirm,
      cancelLabel: AppConfig.settingsDeleteCancel,
      destructive: true,
    );
    if (!confirmed) return;
    setState(() => _busy = true);
    try {
      await ref.read(sessionProvider.notifier).deleteAccount();
      if (!mounted) return;
      showMessage(context, AppConfig.settingsDeleteSuccess);
      context.go('/login');
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _toggleConsent(Consent consent, bool value) async {
    setState(() => _busy = true);
    try {
      final repository = ref.read(consentRepositoryProvider);
      if (value) {
        await repository.grant(consent.type);
      } else {
        await repository.revoke(consent.type);
      }
      ref.invalidate(consentsProvider);
      if (mounted) showMessage(context, AppConfig.consentUpdated);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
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
    final user = ref.watch(currentUserProvider);
    final consents = ref.watch(consentsProvider);
    return Scaffold(
      appBar: AppBar(title: const Text(AppConfig.settingsTitle)),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(AppConfig.spaceMd),
        child: ConstrainedBody(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SectionCard(
                title: AppConfig.settingsAccount,
                child: Column(
                  children: [
                    LabelValue(
                      label: AppConfig.registerDisplayName,
                      value: user?.displayName ?? '',
                    ),
                    LabelValue(
                      label: AppConfig.loginEmail,
                      value: user?.email ?? '',
                    ),
                  ],
                ),
              ),
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.settingsConsents,
                child: AsyncValueWidget<ConsentOverview>(
                  value: consents,
                  onRetry: () => ref.invalidate(consentsProvider),
                  builder: (overview) => Column(
                    children: [
                      for (final consent in overview.items)
                        CheckboxListTile(
                          contentPadding: EdgeInsets.zero,
                          value: consent.active,
                          onChanged: _busy
                              ? null
                              : (value) =>
                                    _toggleConsent(consent, value ?? false),
                          title: Text(AppConfig.consentLabel(consent.type)),
                          subtitle: Text(
                            AppConfig.consentDescription(consent.type),
                          ),
                          secondary: StatusChip(
                            status: consent.required ? 'PENDING' : 'accepted',
                            label: consent.required
                                ? AppConfig.consentRequiredBadge
                                : AppConfig.consentOptionalBadge,
                          ),
                        ),
                      Align(
                        alignment: Alignment.centerLeft,
                        child: TextButton.icon(
                          onPressed: _showPrivacy,
                          icon: const Icon(Icons.privacy_tip_outlined),
                          label: const Text(AppConfig.consentPrivacyLink),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.settingsAccount,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    OutlinedButton.icon(
                      onPressed: _busy ? null : _export,
                      icon: const Icon(Icons.download_outlined),
                      label: const Text(AppConfig.settingsExportTitle),
                    ),
                    const SizedBox(height: AppConfig.spaceSm),
                    OutlinedButton.icon(
                      onPressed: () => context.go('/profile/edit'),
                      icon: const Icon(Icons.edit_outlined),
                      label: const Text(AppConfig.profileEditTitle),
                    ),
                    const SizedBox(height: AppConfig.spaceSm),
                    OutlinedButton.icon(
                      onPressed: _busy ? null : _logout,
                      icon: const Icon(Icons.logout),
                      label: const Text(AppConfig.actionLogout),
                    ),
                    const SizedBox(height: AppConfig.spaceSm),
                    TextButton(
                      onPressed: _busy ? null : _deleteAccount,
                      style: TextButton.styleFrom(
                        foregroundColor: Theme.of(context).colorScheme.error,
                      ),
                      child: const Text(AppConfig.settingsDeleteTitle),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: AppConfig.spaceMd),
              SectionCard(
                title: AppConfig.settingsAboutTitle,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text(AppConfig.settingsAbout),
                    const SizedBox(height: AppConfig.spaceSm),
                    LabelValue(
                      label: AppConfig.settingsVersion,
                      value: AppConfig.appVersion,
                    ),
                    TextButton(
                      onPressed: _showPrivacy,
                      child: const Text(AppConfig.settingsPrivacyPolicy),
                    ),
                    TextButton(
                      onPressed: () => showDialog<void>(
                        context: context,
                        builder: (context) => AlertDialog(
                          title: const Text(AppConfig.settingsImprint),
                          content: const Text(AppConfig.settingsImprintBody),
                          actions: [
                            TextButton(
                              onPressed: () => Navigator.of(context).pop(),
                              child: const Text(AppConfig.actionClose),
                            ),
                          ],
                        ),
                      ),
                      child: const Text(AppConfig.settingsImprint),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
