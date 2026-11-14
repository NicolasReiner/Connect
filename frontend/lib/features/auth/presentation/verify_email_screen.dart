import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../shared/widgets.dart';

class VerifyEmailScreen extends ConsumerStatefulWidget {
  const VerifyEmailScreen({super.key, this.initialToken});

  final String? initialToken;

  @override
  ConsumerState<VerifyEmailScreen> createState() => _VerifyEmailScreenState();
}

class _VerifyEmailScreenState extends ConsumerState<VerifyEmailScreen> {
  final _formKey = GlobalKey<FormState>();
  late final TextEditingController _token = TextEditingController(
    text: widget.initialToken ?? '',
  );

  @override
  void dispose() {
    _token.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!(_formKey.currentState?.validate() ?? false)) return;
    try {
      await ref.read(sessionProvider.notifier).verifyEmail(_token.text);
      if (mounted) {
        showMessage(context, AppConfig.verifyEmailSuccess);
        context.go('/');
      }
    } on ApiException catch (error) {
      if (mounted) {
        showMessage(context, error.message, isError: true);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final session = ref.watch(sessionProvider);
    return Scaffold(
      appBar: AppBar(),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(AppConfig.spaceLg),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 440),
            child: Form(
              key: _formKey,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Icon(
                    Icons.mark_email_read_outlined,
                    size: AppConfig.iconLg,
                    color: Theme.of(context).colorScheme.primary,
                  ),
                  const SizedBox(height: AppConfig.spaceMd),
                  Text(
                    AppConfig.verifyEmailTitle,
                    style: Theme.of(context).textTheme.headlineSmall,
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: AppConfig.spaceSm),
                  Text(
                    AppConfig.verifyEmailSubtitle,
                    style: Theme.of(context).textTheme.bodyMedium,
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: AppConfig.spaceLg),
                  TextFormField(
                    controller: _token,
                    decoration: const InputDecoration(
                      labelText: AppConfig.verifyEmailToken,
                      prefixIcon: Icon(Icons.key_outlined),
                    ),
                    validator: (value) => (value?.trim().isEmpty ?? true)
                        ? AppConfig.validationError
                        : null,
                  ),
                  const SizedBox(height: AppConfig.spaceMd),
                  FilledButton(
                    onPressed: session.busy ? null : _submit,
                    child: session.busy
                        ? const SizedBox(
                            width: AppConfig.iconMd,
                            height: AppConfig.iconMd,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Text(AppConfig.verifyEmailButton),
                  ),
                  const SizedBox(height: AppConfig.spaceMd),
                  TextButton(
                    onPressed: () => context.go('/login'),
                    child: const Text(AppConfig.registerHasAccount),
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
