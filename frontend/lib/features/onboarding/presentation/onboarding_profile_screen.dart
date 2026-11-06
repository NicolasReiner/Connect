import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/account_models.dart';
import '../../../shared/onboarding_scaffold.dart';
import '../../../shared/widgets.dart';

class OnboardingProfileScreen extends ConsumerWidget {
  const OnboardingProfileScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final profile = ref.watch(profileProvider);
    return AsyncValueWidget<Profile>(
      value: profile,
      onRetry: () => ref.invalidate(profileProvider),
      builder: (data) => _ProfileForm(
        key: ValueKey(data.updatedAt),
        profile: data,
        isOnboarding: true,
      ),
    );
  }
}

class ProfileEditScreen extends ConsumerWidget {
  const ProfileEditScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final profile = ref.watch(profileProvider);
    return Scaffold(
      appBar: AppBar(title: const Text(AppConfig.profileEditTitle)),
      body: AsyncValueWidget<Profile>(
        value: profile,
        onRetry: () => ref.invalidate(profileProvider),
        builder: (data) => _ProfileForm(
          key: ValueKey(data.updatedAt),
          profile: data,
          isOnboarding: false,
        ),
      ),
    );
  }
}

class _ProfileForm extends ConsumerStatefulWidget {
  const _ProfileForm({
    super.key,
    required this.profile,
    required this.isOnboarding,
  });

  final Profile profile;
  final bool isOnboarding;

  @override
  ConsumerState<_ProfileForm> createState() => _ProfileFormState();
}

class _ProfileFormState extends ConsumerState<_ProfileForm> {
  final _formKey = GlobalKey<FormState>();
  late final TextEditingController _headline = TextEditingController(
    text: widget.profile.headline,
  );
  late final TextEditingController _bio = TextEditingController(
    text: widget.profile.bio,
  );
  late final TextEditingController _timezone = TextEditingController(
    text: widget.profile.timezone,
  );
  late final TextEditingController _availability = TextEditingController(
    text: widget.profile.availability,
  );
  late bool _openToIntros = widget.profile.openToIntros;
  bool _busy = false;

  @override
  void dispose() {
    _headline.dispose();
    _bio.dispose();
    _timezone.dispose();
    _availability.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    if (!(_formKey.currentState?.validate() ?? false)) return;
    setState(() => _busy = true);
    try {
      await ref
          .read(profileRepositoryProvider)
          .updateProfile(
            headline: _headline.text.trim(),
            bio: _bio.text.trim(),
            timezone: _timezone.text.trim(),
            availability: _availability.text.trim(),
            avatarUrl: widget.profile.avatarUrl,
            openToIntros: _openToIntros,
          );
      ref.invalidate(profileProvider);
      if (!mounted) return;
      showMessage(context, AppConfig.profileSaved);
      if (widget.isOnboarding) {
        context.go('/onboarding/skills');
      } else {
        context.pop();
      }
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final content = Form(
      key: _formKey,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SectionCard(
            child: Column(
              children: [
                TextFormField(
                  controller: _headline,
                  textCapitalization: TextCapitalization.sentences,
                  maxLength: AppConfig.maxHeadlineLength,
                  decoration: const InputDecoration(
                    labelText: AppConfig.fieldHeadline,
                    hintText: AppConfig.fieldHeadlineHint,
                  ),
                  validator: (value) => (value?.trim().isEmpty ?? true)
                      ? AppConfig.profileSetupNeeded
                      : null,
                ),
                const SizedBox(height: AppConfig.spaceSm),
                TextFormField(
                  controller: _bio,
                  maxLines: 4,
                  maxLength: AppConfig.maxBioLength,
                  textCapitalization: TextCapitalization.sentences,
                  decoration: const InputDecoration(
                    labelText: AppConfig.fieldBio,
                    hintText: AppConfig.fieldBioHint,
                    alignLabelWithHint: true,
                  ),
                ),
                const SizedBox(height: AppConfig.spaceSm),
                TextFormField(
                  controller: _timezone,
                  decoration: const InputDecoration(
                    labelText: AppConfig.fieldTimezone,
                    hintText: AppConfig.fieldTimezoneHint,
                  ),
                ),
                const SizedBox(height: AppConfig.spaceMd),
                TextFormField(
                  controller: _availability,
                  decoration: const InputDecoration(
                    labelText: AppConfig.fieldAvailability,
                    hintText: AppConfig.fieldAvailabilityHint,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: AppConfig.spaceMd),
          SectionCard(
            child: SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: _openToIntros,
              onChanged: (value) => setState(() => _openToIntros = value),
              title: const Text(AppConfig.fieldOpenToIntros),
              subtitle: const Text(AppConfig.fieldOpenToIntrosHint),
            ),
          ),
          const SizedBox(height: AppConfig.spaceLg),
          FilledButton(
            onPressed: _busy ? null : _save,
            child: _busy
                ? const SizedBox(
                    width: AppConfig.iconMd,
                    height: AppConfig.iconMd,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : Text(
                    widget.isOnboarding
                        ? AppConfig.actionNext
                        : AppConfig.actionSave,
                  ),
          ),
        ],
      ),
    );

    if (!widget.isOnboarding) {
      return SingleChildScrollView(
        padding: const EdgeInsets.all(AppConfig.spaceMd),
        child: ConstrainedBody(child: content),
      );
    }
    return OnboardingScaffold(
      title: AppConfig.onboardingProfileTitle,
      subtitle: AppConfig.onboardingProfileSubtitle,
      step: 0,
      child: content,
    );
  }
}
