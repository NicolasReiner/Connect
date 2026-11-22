import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/account_models.dart';
import '../../../data/repositories/profile_repository.dart';
import '../../../shared/onboarding_scaffold.dart';
import '../../../shared/speech_input.dart';
import '../../../shared/widgets.dart';

class OnboardingSkillsScreen extends ConsumerWidget {
  const OnboardingSkillsScreen({super.key, this.isOnboarding = true});

  final bool isOnboarding;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final snapshot = ref.watch(skillsProvider);
    return AsyncValueWidget<SkillsSnapshot>(
      value: snapshot,
      onRetry: () => ref.invalidate(skillsProvider),
      builder: (data) =>
          _SkillsForm(snapshot: data, isOnboarding: isOnboarding),
    );
  }
}

class _SkillsForm extends ConsumerStatefulWidget {
  const _SkillsForm({required this.snapshot, required this.isOnboarding});

  final SkillsSnapshot snapshot;
  final bool isOnboarding;

  @override
  ConsumerState<_SkillsForm> createState() => _SkillsFormState();
}

class _SkillsFormState extends ConsumerState<_SkillsForm> {
  final _search = TextEditingController();
  late final TextEditingController _interests = TextEditingController(
    text: widget.snapshot.interests.join(', '),
  );
  late final List<ProfileSkill> _skills = [...widget.snapshot.skills];
  String _query = '';
  bool _busy = false;

  @override
  void dispose() {
    _search.dispose();
    _interests.dispose();
    super.dispose();
  }

  bool _contains(String skillId) => _skills.any((skill) => skill.id == skillId);

  void _add(Skill skill) {
    if (_contains(skill.id)) {
      showMessage(context, AppConfig.skillAlreadyAdded);
      return;
    }
    setState(() {
      _skills.add(
        ProfileSkill(
          id: skill.id,
          name: skill.name,
          level: 'intermediate',
          years: 0,
        ),
      );
    });
  }

  void _remove(String skillId) {
    setState(() => _skills.removeWhere((skill) => skill.id == skillId));
  }

  void _changeLevel(String skillId, String? level) {
    if (level == null) return;
    setState(() {
      final index = _skills.indexWhere((skill) => skill.id == skillId);
      if (index < 0) return;
      final skill = _skills[index];
      _skills[index] = ProfileSkill(
        id: skill.id,
        name: skill.name,
        level: level,
        years: skill.years,
      );
    });
  }

  Future<void> _save() async {
    if (_skills.isEmpty) {
      showMessage(context, AppConfig.skillsRequired, isError: true);
      return;
    }
    setState(() => _busy = true);
    final repo = ref.read(profileRepositoryProvider);
    try {
      await repo.replaceSkills(_skills);
      final interests = _interests.text
          .split(',')
          .map((interest) => interest.trim())
          .where((interest) => interest.isNotEmpty)
          .toSet()
          .toList(growable: false);
      await repo.replaceInterests(interests);
      ref.invalidate(skillsProvider);
      ref.invalidate(profileProvider);
      if (!mounted) return;
      showMessage(context, AppConfig.skillsSaved);
      if (widget.isOnboarding) {
        context.go('/onboarding/consent');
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
    final searchResults = _query.trim().length >= 2
        ? ref.watch(skillSearchProvider(_query))
        : const AsyncValue<List<Skill>>.data(<Skill>[]);
    final content = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SectionCard(
          title: AppConfig.profileSkillsTitle,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SpeechInputField(
                controller: _search,
                decoration: const InputDecoration(
                  labelText: AppConfig.skillSearchHint,
                  prefixIcon: Icon(Icons.search),
                ),
                onChanged: (value) => setState(() => _query = value),
              ),
              if (_query.trim().length >= 2) ...[
                const SizedBox(height: AppConfig.spaceSm),
                searchResults.when(
                  loading: () => const LinearProgressIndicator(),
                  error: (error, _) => Text(
                    error is ApiException
                        ? error.message
                        : AppConfig.errorGeneric,
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                  data: (results) => results.isEmpty
                      ? const Padding(
                          padding: EdgeInsets.only(top: AppConfig.spaceSm),
                          child: Text(AppConfig.skillEmptySearch),
                        )
                      : Column(
                          children: [
                            for (final skill in results)
                              ListTile(
                                contentPadding: EdgeInsets.zero,
                                dense: true,
                                title: Text(skill.name),
                                trailing: IconButton(
                                  tooltip: AppConfig.actionAdd,
                                  onPressed: _contains(skill.id)
                                      ? null
                                      : () => _add(skill),
                                  icon: const Icon(Icons.add_circle_outline),
                                ),
                              ),
                          ],
                        ),
                ),
              ],
              const SizedBox(height: AppConfig.spaceMd),
              if (_skills.isEmpty)
                const Text(AppConfig.profileNoSkills)
              else
                for (final skill in _skills)
                  Padding(
                    padding: const EdgeInsets.only(bottom: AppConfig.spaceSm),
                    child: Row(
                      children: [
                        Expanded(
                          child: Text(
                            skill.name,
                            style: Theme.of(context).textTheme.bodyLarge,
                          ),
                        ),
                        DropdownButton<String>(
                          value: skill.level,
                          onChanged: (value) => _changeLevel(skill.id, value),
                          items: const [
                            DropdownMenuItem(
                              value: 'beginner',
                              child: Text(AppConfig.skillLevelBeginner),
                            ),
                            DropdownMenuItem(
                              value: 'intermediate',
                              child: Text(AppConfig.skillLevelIntermediate),
                            ),
                            DropdownMenuItem(
                              value: 'expert',
                              child: Text(AppConfig.skillLevelExpert),
                            ),
                          ],
                        ),
                        IconButton(
                          tooltip: AppConfig.actionRemove,
                          onPressed: () => _remove(skill.id),
                          icon: const Icon(Icons.close),
                        ),
                      ],
                    ),
                  ),
            ],
          ),
        ),
        const SizedBox(height: AppConfig.spaceMd),
        SectionCard(
          title: AppConfig.interestsLabel,
          child: TextField(
            controller: _interests,
            maxLines: 2,
            decoration: const InputDecoration(
              hintText: AppConfig.interestsHint,
            ),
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
    );
    if (!widget.isOnboarding) {
      return Scaffold(
        appBar: AppBar(title: const Text(AppConfig.profileEditSkills)),
        body: SingleChildScrollView(
          padding: const EdgeInsets.all(AppConfig.spaceMd),
          child: content,
        ),
      );
    }
    return OnboardingScaffold(
      title: AppConfig.onboardingSkillsTitle,
      subtitle: AppConfig.onboardingSkillsSubtitle,
      step: 1,
      onBack: () => context.go('/onboarding/profile'),
      child: content,
    );
  }
}
