import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/dto/account_models.dart';
import '../../../shared/widgets.dart';
import 'points_card.dart';

class ProfileScreen extends ConsumerWidget {
  const ProfileScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final profile = ref.watch(profileProvider);
    return Scaffold(
      appBar: AppBar(
        title: const Text(AppConfig.navProfile),
        actions: [
          IconButton(
            tooltip: AppConfig.actionEdit,
            onPressed: () => context.go('/profile/edit'),
            icon: const Icon(Icons.edit_outlined),
          ),
          IconButton(
            tooltip: AppConfig.settingsTitle,
            onPressed: () => context.go('/settings'),
            icon: const Icon(Icons.settings_outlined),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () async => ref.invalidate(profileProvider),
        child: AsyncValueWidget<Profile>(
          value: profile,
          onRetry: () => ref.invalidate(profileProvider),
          builder: (data) => SingleChildScrollView(
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.all(AppConfig.spaceMd),
            child: ConstrainedBody(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SectionCard(
                    child: Column(
                      children: [
                        PersonAvatar(
                          name: data.displayName,
                          avatarUrl: data.avatarUrl.isEmpty
                              ? null
                              : data.avatarUrl,
                          radius: AppConfig.iconLg,
                        ),
                        const SizedBox(height: AppConfig.spaceSm),
                        Text(
                          data.displayName,
                          style: Theme.of(context).textTheme.titleLarge,
                          textAlign: TextAlign.center,
                        ),
                        const SizedBox(height: AppConfig.spaceXs),
                        Text(
                          data.headline.isEmpty
                              ? AppConfig.profileNoHeadline
                              : data.headline,
                          style: Theme.of(context).textTheme.bodyMedium,
                          textAlign: TextAlign.center,
                        ),
                        const SizedBox(height: AppConfig.spaceSm),
                        StatusChip(
                          status: data.openToIntros ? 'APPROVED' : 'closed',
                          label: data.openToIntros
                              ? AppConfig.profileOpenToIntros
                              : AppConfig.profileClosedToIntros,
                        ),
                      ],
                    ),
                  ),
                  if (data.bio.isNotEmpty) ...[
                    const SizedBox(height: AppConfig.spaceMd),
                    SectionCard(
                      title: AppConfig.fieldBio,
                      child: Text(data.bio),
                    ),
                  ],
                  if (AppConfig.enablePoints) ...[
                    const SizedBox(height: AppConfig.spaceMd),
                    const PointsCard(),
                  ],
                  const SizedBox(height: AppConfig.spaceMd),
                  SectionCard(
                    title: AppConfig.profileSkillsTitle,
                    trailing: TextButton(
                      onPressed: () => context.go('/profile/skills'),
                      child: const Text(AppConfig.profileEditSkills),
                    ),
                    child: data.skills.isEmpty
                        ? const Text(AppConfig.profileNoSkills)
                        : Wrap(
                            spacing: AppConfig.spaceSm,
                            runSpacing: AppConfig.spaceSm,
                            children: [
                              for (final skill in data.skills)
                                Chip(
                                  label: Text(
                                    '${skill.name}${AppConfig.skillLevelSeparator}${AppConfig.statusLabel(skill.level)}',
                                  ),
                                ),
                            ],
                          ),
                  ),
                  const SizedBox(height: AppConfig.spaceMd),
                  SectionCard(
                    title: AppConfig.profileInterestsTitle,
                    child: data.interests.isEmpty
                        ? const Text(AppConfig.profileNoInterests)
                        : Wrap(
                            spacing: AppConfig.spaceSm,
                            runSpacing: AppConfig.spaceSm,
                            children: [
                              for (final interest in data.interests)
                                Chip(label: Text(interest)),
                            ],
                          ),
                  ),
                  if (data.availability.isNotEmpty) ...[
                    const SizedBox(height: AppConfig.spaceMd),
                    SectionCard(
                      title: AppConfig.fieldAvailability,
                      child: Text(data.availability),
                    ),
                  ],
                  const SizedBox(height: AppConfig.spaceMd),
                  OutlinedButton.icon(
                    onPressed: () => context.go('/network'),
                    icon: const Icon(Icons.groups_outlined),
                    label: const Text(AppConfig.profileNetwork),
                  ),
                  const SizedBox(height: AppConfig.spaceSm),
                  OutlinedButton.icon(
                    onPressed: () => context.go('/settings'),
                    icon: const Icon(Icons.settings_outlined),
                    label: const Text(AppConfig.settingsTitle),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
