import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/dto/deal_models.dart';
import '../../../shared/widgets.dart';

/// The caller's virtual points: available and reserved in accepted deals.
class PointsCard extends ConsumerWidget {
  const PointsCard({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final points = ref.watch(pointsProvider);
    return SectionCard(
      title: AppConfig.pointsTitle,
      child: points.when(
        data: (data) => PointsSummary(points: data),
        loading: () => const LinearProgressIndicator(),
        error: (_, _) => const Text(AppConfig.errorGeneric),
      ),
    );
  }
}

class PointsSummary extends StatelessWidget {
  const PointsSummary({super.key, required this.points});

  final PointsOverview points;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          '${AppConfig.pointsAvailable}: ${AppConfig.pointsAmount(points.balance)}',
          style: theme.textTheme.titleMedium,
        ),
        if (points.reserved > 0) ...[
          const SizedBox(height: AppConfig.spaceXs),
          Text(
            '${AppConfig.pointsReserved}: ${AppConfig.pointsAmount(points.reserved)}',
          ),
        ],
        const SizedBox(height: AppConfig.spaceSm),
        Text(AppConfig.pointsExplainer, style: theme.textTheme.bodySmall),
      ],
    );
  }
}
