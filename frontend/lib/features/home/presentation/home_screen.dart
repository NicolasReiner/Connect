import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/account_models.dart';
import '../../../data/dto/request_models.dart';
import '../../../shared/speech_input.dart';
import '../../../shared/widgets.dart';

class HomeScreen extends ConsumerStatefulWidget {
  const HomeScreen({super.key});

  @override
  ConsumerState<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends ConsumerState<HomeScreen> {
  final _text = TextEditingController();
  String? _communityId;
  bool _submitting = false;

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _submit(List<Community> communities) async {
    final text = _text.text.trim();
    if (text.isEmpty) {
      showMessage(context, AppConfig.homeValidationEmpty, isError: true);
      return;
    }
    if (text.characters.length > AppConfig.maxRequestLength) {
      showMessage(context, AppConfig.homeValidationTooLong, isError: true);
      return;
    }
    final communityId =
        _communityId ?? (communities.isEmpty ? null : communities.first.id);
    if (communityId == null) {
      showMessage(context, AppConfig.homeValidationCommunity, isError: true);
      return;
    }
    setState(() => _submitting = true);
    try {
      final detail = await ref
          .read(requestRepositoryProvider)
          .create(communityId: communityId, text: text);
      ref.invalidate(requestsProvider);
      if (!mounted) return;
      _text.clear();
      context.go('/requests/${detail.id}');
    } on ApiException catch (error) {
      if (mounted) {
        if (error.code == 'CONSENT_REQUIRED') {
          ref.invalidate(consentsProvider);
        }
        showMessage(context, error.message, isError: true);
      }
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final communities = ref.watch(communitiesProvider);
    final consents = ref.watch(consentsProvider);
    final requests = ref.watch(requestsProvider);
    return Scaffold(
      appBar: AppBar(
        title: const Text(AppConfig.platformName),
        actions: [
          IconButton(
            tooltip: AppConfig.notificationsTitle,
            onPressed: () => context.go('/notifications'),
            icon: const _NotificationBell(),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () async {
          ref.invalidate(communitiesProvider);
          ref.invalidate(consentsProvider);
          ref.invalidate(requestsProvider);
        },
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(AppConfig.spaceMd),
          child: ConstrainedBody(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  AppConfig.homeGreeting,
                  style: Theme.of(context).textTheme.headlineSmall,
                ),
                const SizedBox(height: AppConfig.spaceSm),
                Text(
                  AppConfig.homeSubtitle,
                  style: Theme.of(context).textTheme.bodyMedium,
                ),
                const SizedBox(height: AppConfig.spaceLg),
                consents.when(
                  loading: () => const SizedBox.shrink(),
                  error: (_, _) => const SizedBox.shrink(),
                  data: (overview) => overview.hasRequired
                      ? const SizedBox.shrink()
                      : _ConsentBanner(
                          onManage: () => context.go('/onboarding/consent'),
                        ),
                ),
                communities.when(
                  loading: () => const LoadingState(),
                  error: (error, _) => ErrorState(
                    message: error is ApiException
                        ? error.message
                        : AppConfig.errorGeneric,
                    onRetry: () => ref.invalidate(communitiesProvider),
                  ),
                  data: (items) => items.isEmpty
                      ? EmptyState(
                          title: AppConfig.homeNoCommunitiesTitle,
                          body: AppConfig.homeNoCommunitiesBody,
                          icon: Icons.groups_outlined,
                          action: () => context.go('/network'),
                          actionLabel: AppConfig.homeNoCommunitiesAction,
                        )
                      : _RequestComposer(
                          text: _text,
                          communities: items,
                          selectedCommunityId:
                              _communityId ??
                              (items.isEmpty ? null : items.first.id),
                          submitting: _submitting,
                          consentGranted: consents.value?.hasRequired ?? false,
                          onCommunityChanged: (value) =>
                              setState(() => _communityId = value),
                          onSubmit: () => _submit(items),
                        ),
                ),
                const SizedBox(height: AppConfig.spaceLg),
                Text(
                  AppConfig.homeRequestsTitle,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: AppConfig.spaceSm),
                requests.when(
                  loading: () => const Padding(
                    padding: EdgeInsets.all(AppConfig.spaceMd),
                    child: LinearProgressIndicator(),
                  ),
                  error: (error, _) => Text(
                    error is ApiException
                        ? error.message
                        : AppConfig.errorGeneric,
                  ),
                  data: (items) => items.isEmpty
                      ? const Text(AppConfig.homeNoRequests)
                      : Column(
                          children: [
                            for (final request in items)
                              _RequestTile(request: request),
                          ],
                        ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _NotificationBell extends ConsumerWidget {
  const _NotificationBell();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final unread = ref.watch(unreadNotificationsProvider).value ?? 0;
    return Badge(
      isLabelVisible: unread > 0,
      label: Text('$unread'),
      child: const Icon(Icons.notifications_none),
    );
  }
}

class _ConsentBanner extends StatelessWidget {
  const _ConsentBanner({required this.onManage});

  final VoidCallback onManage;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: AppConfig.spaceMd),
      padding: const EdgeInsets.all(AppConfig.spaceMd),
      decoration: BoxDecoration(
        color: Theme.of(context).colorScheme.errorContainer,
        borderRadius: BorderRadius.circular(AppConfig.radiusMd),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            AppConfig.homeConsentMissingTitle,
            style: Theme.of(context).textTheme.titleSmall?.copyWith(
              color: Theme.of(context).colorScheme.onErrorContainer,
            ),
          ),
          const SizedBox(height: AppConfig.spaceXs),
          Text(
            AppConfig.homeConsentMissingBody,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onErrorContainer,
            ),
          ),
          Align(
            alignment: Alignment.centerRight,
            child: TextButton(
              onPressed: onManage,
              child: const Text(AppConfig.homeConsentMissingAction),
            ),
          ),
        ],
      ),
    );
  }
}

class _RequestComposer extends StatelessWidget {
  const _RequestComposer({
    required this.text,
    required this.communities,
    required this.selectedCommunityId,
    required this.submitting,
    required this.consentGranted,
    required this.onCommunityChanged,
    required this.onSubmit,
  });

  final TextEditingController text;
  final List<Community> communities;
  final String? selectedCommunityId;
  final bool submitting;
  final bool consentGranted;
  final ValueChanged<String?> onCommunityChanged;
  final VoidCallback onSubmit;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SpeechInputField(
            controller: text,
            maxLines: 4,
            maxLength: AppConfig.maxRequestLength,
            textCapitalization: TextCapitalization.sentences,
            decoration: const InputDecoration(
              labelText: AppConfig.homeRequestLabel,
              hintText: AppConfig.homeRequestHint,
              alignLabelWithHint: true,
            ),
          ),
          const SizedBox(height: AppConfig.spaceSm),
          Text(
            AppConfig.homeExamples,
            style: Theme.of(context).textTheme.labelMedium,
          ),
          const SizedBox(height: AppConfig.spaceXs),
          Wrap(
            spacing: AppConfig.spaceSm,
            runSpacing: AppConfig.spaceSm,
            children: [
              for (final example in const [
                AppConfig.homeExampleOne,
                AppConfig.homeExampleTwo,
                AppConfig.homeExampleThree,
              ])
                ActionChip(
                  label: Text(example),
                  onPressed: () {
                    text.text = example;
                    text.selection = TextSelection.collapsed(
                      offset: example.length,
                    );
                  },
                ),
            ],
          ),
          const SizedBox(height: AppConfig.spaceMd),
          DropdownButtonFormField<String>(
            initialValue: selectedCommunityId,
            decoration: const InputDecoration(
              labelText: AppConfig.homeCommunityLabel,
            ),
            items: [
              for (final community in communities)
                DropdownMenuItem(
                  value: community.id,
                  child: Text(community.name),
                ),
            ],
            onChanged: onCommunityChanged,
          ),
          const SizedBox(height: AppConfig.spaceMd),
          FilledButton.icon(
            onPressed: submitting || !consentGranted ? null : onSubmit,
            icon: submitting
                ? const SizedBox(
                    width: AppConfig.iconSm,
                    height: AppConfig.iconSm,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.search),
            label: Text(
              submitting ? AppConfig.homeLoading : AppConfig.homeSubmit,
            ),
          ),
        ],
      ),
    );
  }
}

class _RequestTile extends StatelessWidget {
  const _RequestTile({required this.request});

  final RequestSummary request;

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: const EdgeInsets.only(bottom: AppConfig.spaceSm),
      child: ListTile(
        title: Text(request.text, maxLines: 2, overflow: TextOverflow.ellipsis),
        subtitle: Text(AppConfig.formatDate(request.createdAt)),
        trailing: StatusChip(status: request.status),
        onTap: () => context.go('/requests/${request.id}'),
      ),
    );
  }
}
