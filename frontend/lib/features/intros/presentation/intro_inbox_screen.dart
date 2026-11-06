import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/dto/request_models.dart';
import '../../../shared/widgets.dart';

class IntroInboxScreen extends ConsumerStatefulWidget {
  const IntroInboxScreen({super.key});

  @override
  ConsumerState<IntroInboxScreen> createState() => _IntroInboxScreenState();
}

class _IntroInboxScreenState extends ConsumerState<IntroInboxScreen> {
  bool _onlyPending = true;

  @override
  Widget build(BuildContext context) {
    final inbox = ref.watch(introInboxProvider);
    return Scaffold(
      appBar: AppBar(title: const Text(AppConfig.introInboxTitle)),
      body: RefreshIndicator(
        onRefresh: () async => ref.invalidate(introInboxProvider),
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(AppConfig.spaceMd),
          child: ConstrainedBody(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  AppConfig.introInboxSubtitle,
                  style: Theme.of(context).textTheme.bodyMedium,
                ),
                const SizedBox(height: AppConfig.spaceMd),
                SegmentedButton<bool>(
                  segments: [
                    const ButtonSegment(
                      value: true,
                      label: Text(AppConfig.introDecisionPending),
                    ),
                    ButtonSegment(
                      value: false,
                      label: Text(AppConfig.statusLabel('APPROVED')),
                    ),
                  ],
                  selected: {_onlyPending},
                  onSelectionChanged: (value) =>
                      setState(() => _onlyPending = value.first),
                ),
                const SizedBox(height: AppConfig.spaceMd),
                AsyncValueWidget<List<IntroInboxItem>>(
                  value: inbox,
                  onRetry: () => ref.invalidate(introInboxProvider),
                  empty: (items) => items
                      .where((item) => !_onlyPending || item.isPending)
                      .isEmpty,
                  builder: (items) {
                    final filtered = items
                        .where((item) => !_onlyPending || item.isPending)
                        .toList(growable: false);
                    if (filtered.isEmpty) {
                      return const EmptyState(
                        title: AppConfig.introInboxTitle,
                        body: AppConfig.introInboxEmpty,
                        icon: Icons.mark_email_unread_outlined,
                      );
                    }
                    return Column(
                      children: [
                        for (final item in filtered) _IntroCard(item: item),
                      ],
                    );
                  },
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _IntroCard extends StatelessWidget {
  const _IntroCard({required this.item});

  final IntroInboxItem item;

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: const EdgeInsets.only(bottom: AppConfig.spaceSm),
      child: InkWell(
        borderRadius: BorderRadius.circular(AppConfig.radiusMd),
        onTap: () => context.go('/intros/${item.id}'),
        child: Padding(
          padding: const EdgeInsets.all(AppConfig.spaceMd),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      AppConfig.introInboxLine(
                        item.requesterName,
                        item.targetName,
                      ),
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                  ),
                  StatusChip(status: item.status),
                ],
              ),
              const SizedBox(height: AppConfig.spaceSm),
              Text(
                item.requestText,
                maxLines: 3,
                overflow: TextOverflow.ellipsis,
              ),
              const SizedBox(height: AppConfig.spaceSm),
              Row(
                children: [
                  const Icon(Icons.schedule, size: AppConfig.iconSm),
                  const SizedBox(width: AppConfig.spaceXs),
                  Text(
                    '${AppConfig.introExpires}: ${AppConfig.formatDateTime(item.expiresAt)}',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
