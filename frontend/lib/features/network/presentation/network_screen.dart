import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../data/dto/account_models.dart';
import '../../../shared/onboarding_scaffold.dart';
import '../../../shared/widgets.dart';

class NetworkScreen extends ConsumerStatefulWidget {
  const NetworkScreen({super.key, this.isOnboarding = false});

  final bool isOnboarding;

  @override
  ConsumerState<NetworkScreen> createState() => _NetworkScreenState();
}

class _NetworkScreenState extends ConsumerState<NetworkScreen> {
  final _invite = TextEditingController();
  final _memberSearch = TextEditingController();
  Timer? _debounce;
  String? _selectedCommunityId;
  String _query = '';
  String? _busyId;
  bool _joining = false;

  @override
  void dispose() {
    _invite.dispose();
    _memberSearch.dispose();
    _debounce?.cancel();
    super.dispose();
  }

  Future<void> _join() async {
    if (_invite.text.trim().isEmpty) return;
    setState(() => _joining = true);
    try {
      await ref
          .read(networkRepositoryProvider)
          .joinCommunity(_invite.text.trim());
      ref.invalidate(communitiesProvider);
      _invite.clear();
      if (mounted) showMessage(context, AppConfig.networkJoined);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _joining = false);
    }
  }

  Future<void> _inviteMember(Person person, String communityId) async {
    setState(() => _busyId = person.id);
    try {
      await ref
          .read(networkRepositoryProvider)
          .inviteConnection(targetId: person.id, communityId: communityId);
      ref.invalidate(connectionsProvider);
      if (mounted) showMessage(context, AppConfig.networkInviteSent);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busyId = null);
    }
  }

  Future<void> _decide(Connection connection, bool accept) async {
    setState(() => _busyId = connection.id);
    try {
      final repo = ref.read(networkRepositoryProvider);
      if (accept) {
        await repo.acceptConnection(connection.id);
      } else {
        await repo.declineConnection(connection.id);
      }
      ref.invalidate(connectionsProvider);
      if (mounted) {
        showMessage(
          context,
          accept ? AppConfig.networkAccepted : AppConfig.networkDeclined,
        );
      }
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busyId = null);
    }
  }

  Future<void> _block(Connection connection) async {
    final confirmed = await showConfirmDialog(
      context,
      title: AppConfig.networkBlock,
      body: AppConfig.networkBlockHint,
      confirmLabel: AppConfig.networkBlock,
      destructive: true,
    );
    if (!confirmed) return;
    try {
      await ref.read(networkRepositoryProvider).blockUser(connection.peer.id);
      ref.invalidate(connectionsProvider);
      if (mounted) showMessage(context, AppConfig.networkBlocked);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    }
  }

  Future<void> _report(Connection connection, String? communityId) async {
    if (communityId == null) {
      if (mounted) showMessage(context, AppConfig.errorGeneric, isError: true);
      return;
    }
    final reason = await _askReportReason();
    if (reason == null || reason.trim().isEmpty) return;
    try {
      await ref
          .read(networkRepositoryProvider)
          .report(
            communityId: communityId,
            targetType: 'user',
            targetId: connection.peer.id,
            reason: reason.trim(),
          );
      if (mounted) showMessage(context, AppConfig.networkReportSent);
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    }
  }

  Future<String?> _askReportReason() {
    final controller = TextEditingController();
    return showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text(AppConfig.networkReport),
        content: TextField(
          controller: controller,
          maxLines: 3,
          decoration: const InputDecoration(
            labelText: AppConfig.networkReportReason,
            hintText: AppConfig.networkReportHint,
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text(AppConfig.actionCancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(controller.text),
            child: const Text(AppConfig.actionSend),
          ),
        ],
      ),
    );
  }

  void _finishOnboarding() {
    ref.read(sessionProvider.notifier).setOnboardingComplete(true);
    context.go('/');
  }

  @override
  Widget build(BuildContext context) {
    final communities = ref.watch(communitiesProvider);
    final connections = ref.watch(connectionsProvider);
    final userId = ref.watch(currentUserProvider)?.id;
    final content = _buildContent(context, communities, connections, userId);
    if (!widget.isOnboarding) {
      return Scaffold(
        appBar: AppBar(title: const Text(AppConfig.profileNetwork)),
        body: SingleChildScrollView(
          padding: const EdgeInsets.all(AppConfig.spaceMd),
          child: ConstrainedBody(child: content),
        ),
      );
    }
    return OnboardingScaffold(
      title: AppConfig.onboardingNetworkTitle,
      subtitle: AppConfig.onboardingNetworkSubtitle,
      step: 3,
      onBack: () => context.go('/onboarding/consent'),
      actions: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          FilledButton(
            onPressed: _finishOnboarding,
            child: const Text(AppConfig.actionFinish),
          ),
          TextButton(
            onPressed: _finishOnboarding,
            child: const Text(AppConfig.actionSkip),
          ),
        ],
      ),
      child: content,
    );
  }

  Widget _buildContent(
    BuildContext context,
    AsyncValue<List<Community>> communities,
    AsyncValue<List<Connection>> connections,
    String? userId,
  ) {
    final communityList = communities.value ?? const <Community>[];
    final selectedId =
        _selectedCommunityId ??
        (communityList.isEmpty ? null : communityList.first.id);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SectionCard(
          title: AppConfig.networkJoinTitle,
          child: Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _invite,
                  textCapitalization: TextCapitalization.characters,
                  decoration: const InputDecoration(
                    labelText: AppConfig.networkInviteCode,
                    prefixIcon: Icon(Icons.vpn_key_outlined),
                  ),
                ),
              ),
              const SizedBox(width: AppConfig.spaceSm),
              FilledButton(
                onPressed: _joining ? null : _join,
                child: const Text(AppConfig.networkJoinButton),
              ),
            ],
          ),
        ),
        const SizedBox(height: AppConfig.spaceMd),
        communities.when(
          loading: () => const LoadingState(),
          error: (error, _) => ErrorState(
            message: error is ApiException
                ? error.message
                : AppConfig.errorGeneric,
            onRetry: () => ref.invalidate(communitiesProvider),
          ),
          data: (items) => items.isEmpty
              ? const SectionCard(child: Text(AppConfig.networkNoCommunities))
              : SectionCard(
                  title: AppConfig.networkCommunities,
                  child: Wrap(
                    spacing: AppConfig.spaceSm,
                    runSpacing: AppConfig.spaceSm,
                    children: [
                      for (final community in items)
                        ChoiceChip(
                          label: Text(community.name),
                          selected: community.id == selectedId,
                          onSelected: (_) => setState(
                            () => _selectedCommunityId = community.id,
                          ),
                        ),
                    ],
                  ),
                ),
        ),
        const SizedBox(height: AppConfig.spaceMd),
        connections.when(
          loading: () => const LoadingState(),
          error: (error, _) => ErrorState(
            message: error is ApiException
                ? error.message
                : AppConfig.errorGeneric,
            onRetry: () => ref.invalidate(connectionsProvider),
          ),
          data: (items) => _ConnectionsSection(
            connections: items,
            userId: userId,
            busyId: _busyId,
            onDecision: _decide,
            onBlock: _block,
            onReport: (connection) => _report(connection, selectedId),
          ),
        ),
        if (selectedId != null) ...[
          const SizedBox(height: AppConfig.spaceMd),
          _MembersSection(
            communityId: selectedId,
            userId: userId,
            controller: _memberSearch,
            query: _query,
            busyId: _busyId,
            onQueryChanged: _onQueryChanged,
            onInvite: (person) => _inviteMember(person, selectedId),
          ),
        ],
      ],
    );
  }

  void _onQueryChanged(String value) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 350), () {
      if (mounted) setState(() => _query = value);
    });
  }
}

class _ConnectionsSection extends StatelessWidget {
  const _ConnectionsSection({
    required this.connections,
    required this.userId,
    required this.busyId,
    required this.onDecision,
    required this.onBlock,
    required this.onReport,
  });

  final List<Connection> connections;
  final String? userId;
  final String? busyId;
  final Future<void> Function(Connection, bool) onDecision;
  final Future<void> Function(Connection) onBlock;
  final Future<void> Function(Connection) onReport;

  @override
  Widget build(BuildContext context) {
    final pending = connections.where((c) => c.isPending).toList();
    final accepted = connections.where((c) => c.isAccepted).toList();
    return SectionCard(
      title: AppConfig.networkConnections,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (pending.isNotEmpty) ...[
            Text(
              AppConfig.networkPending,
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: AppConfig.spaceSm),
            for (final connection in pending)
              ListTile(
                contentPadding: EdgeInsets.zero,
                leading: PersonAvatar(name: connection.peer.displayName),
                title: Text(connection.peer.displayName),
                subtitle: Text(
                  connection.peer.headline ?? AppConfig.networkPendingBadge,
                ),
                trailing: connection.requestedBy == userId
                    ? StatusChip(status: 'pending')
                    : Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          IconButton(
                            tooltip: AppConfig.networkDecline,
                            onPressed: busyId == null
                                ? () => onDecision(connection, false)
                                : null,
                            icon: const Icon(Icons.close),
                          ),
                          IconButton(
                            tooltip: AppConfig.networkAccept,
                            onPressed: busyId == null
                                ? () => onDecision(connection, true)
                                : null,
                            icon: const Icon(Icons.check),
                          ),
                        ],
                      ),
              ),
            const Divider(height: AppConfig.spaceLg),
          ],
          if (accepted.isEmpty)
            const Text(AppConfig.networkNoConnections)
          else
            for (final connection in accepted)
              ListTile(
                contentPadding: EdgeInsets.zero,
                leading: PersonAvatar(name: connection.peer.displayName),
                title: Text(connection.peer.displayName),
                subtitle: Text(
                  connection.peer.headline ?? AppConfig.networkConnectedBadge,
                ),
                trailing: PopupMenuButton<String>(
                  onSelected: (value) {
                    if (value == 'block') onBlock(connection);
                    if (value == 'report') onReport(connection);
                  },
                  itemBuilder: (context) => const [
                    PopupMenuItem(
                      value: 'block',
                      child: Text(AppConfig.networkBlock),
                    ),
                    PopupMenuItem(
                      value: 'report',
                      child: Text(AppConfig.networkReport),
                    ),
                  ],
                ),
              ),
        ],
      ),
    );
  }
}

class _MembersSection extends ConsumerWidget {
  const _MembersSection({
    required this.communityId,
    required this.userId,
    required this.controller,
    required this.query,
    required this.busyId,
    required this.onQueryChanged,
    required this.onInvite,
  });

  final String communityId;
  final String? userId;
  final TextEditingController controller;
  final String query;
  final String? busyId;
  final ValueChanged<String> onQueryChanged;
  final Future<void> Function(Person) onInvite;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final members = ref.watch(
      memberSearchProvider((communityId: communityId, query: query)),
    );
    return SectionCard(
      title: AppConfig.networkSearchMembers,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
            controller: controller,
            decoration: const InputDecoration(
              hintText: AppConfig.networkSearchMembers,
              prefixIcon: Icon(Icons.search),
            ),
            onChanged: onQueryChanged,
          ),
          const SizedBox(height: AppConfig.spaceSm),
          members.when(
            loading: () => const LinearProgressIndicator(),
            error: (error, _) => Text(
              error is ApiException ? error.message : AppConfig.errorGeneric,
              style: Theme.of(context).textTheme.bodySmall,
            ),
            data: (items) {
              final filtered = items
                  .where((person) => person.id != userId)
                  .toList(growable: false);
              if (filtered.isEmpty) {
                return const Text(AppConfig.networkMembersEmpty);
              }
              return Column(
                children: [
                  for (final person in filtered)
                    ListTile(
                      contentPadding: EdgeInsets.zero,
                      leading: PersonAvatar(name: person.displayName),
                      title: Text(person.displayName),
                      subtitle: person.headline == null
                          ? null
                          : Text(person.headline!),
                      trailing: OutlinedButton(
                        onPressed: busyId == null
                            ? () => onInvite(person)
                            : null,
                        child: const Text(AppConfig.networkInvite),
                      ),
                    ),
                ],
              );
            },
          ),
        ],
      ),
    );
  }
}
