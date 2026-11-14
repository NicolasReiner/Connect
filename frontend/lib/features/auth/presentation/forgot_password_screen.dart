import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../application/providers.dart';
import '../../../core/config/app_config.dart';
import '../../../data/api/api_client.dart';
import '../../../shared/widgets.dart';

class ForgotPasswordScreen extends ConsumerStatefulWidget {
  const ForgotPasswordScreen({super.key});

  @override
  ConsumerState<ForgotPasswordScreen> createState() =>
      _ForgotPasswordScreenState();
}

class _ForgotPasswordScreenState extends ConsumerState<ForgotPasswordScreen> {
  final _requestForm = GlobalKey<FormState>();
  final _confirmForm = GlobalKey<FormState>();
  final _email = TextEditingController();
  final _token = TextEditingController();
  final _password = TextEditingController();
  bool _busy = false;
  bool _tokenRequested = false;
  bool _obscure = true;

  @override
  void dispose() {
    _email.dispose();
    _token.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _request() async {
    if (!(_requestForm.currentState?.validate() ?? false)) return;
    setState(() => _busy = true);
    try {
      final devToken = await ref
          .read(authRepositoryProvider)
          .requestPasswordReset(_email.text.trim());
      if (!mounted) return;
      setState(() {
        _tokenRequested = true;
        if (devToken != null && devToken.isNotEmpty) {
          _token.text = devToken;
        }
      });
      if (devToken != null && devToken.isNotEmpty) {
        showMessage(context, AppConfig.verifyEmailDevToken);
      }
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _confirm() async {
    if (!(_confirmForm.currentState?.validate() ?? false)) return;
    setState(() => _busy = true);
    try {
      await ref
          .read(authRepositoryProvider)
          .confirmPasswordReset(
            token: _token.text.trim(),
            newPassword: _password.text,
          );
      if (!mounted) return;
      showMessage(context, AppConfig.forgotPasswordSuccess);
      context.go('/login');
    } on ApiException catch (error) {
      if (mounted) showMessage(context, error.message, isError: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(AppConfig.spaceLg),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 440),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  AppConfig.forgotPasswordTitle,
                  style: Theme.of(context).textTheme.headlineSmall,
                ),
                const SizedBox(height: AppConfig.spaceSm),
                Text(
                  AppConfig.forgotPasswordSubtitle,
                  style: Theme.of(context).textTheme.bodyMedium,
                ),
                const SizedBox(height: AppConfig.spaceLg),
                Form(
                  key: _requestForm,
                  child: Column(
                    children: [
                      TextFormField(
                        controller: _email,
                        keyboardType: TextInputType.emailAddress,
                        decoration: const InputDecoration(
                          labelText: AppConfig.loginEmail,
                          prefixIcon: Icon(Icons.mail_outline),
                        ),
                        validator: (value) => (value?.trim().isEmpty ?? true)
                            ? AppConfig.authEmailRequired
                            : null,
                      ),
                      const SizedBox(height: AppConfig.spaceMd),
                      FilledButton(
                        onPressed: _busy ? null : _request,
                        child: const Text(AppConfig.forgotPasswordRequest),
                      ),
                    ],
                  ),
                ),
                if (_tokenRequested) ...[
                  const Divider(height: AppConfig.spaceXl),
                  Form(
                    key: _confirmForm,
                    child: Column(
                      children: [
                        TextFormField(
                          controller: _token,
                          decoration: const InputDecoration(
                            labelText: AppConfig.forgotPasswordToken,
                            prefixIcon: Icon(Icons.key_outlined),
                          ),
                          validator: (value) => (value?.trim().isEmpty ?? true)
                              ? AppConfig.validationError
                              : null,
                        ),
                        const SizedBox(height: AppConfig.spaceMd),
                        TextFormField(
                          controller: _password,
                          obscureText: _obscure,
                          decoration: InputDecoration(
                            labelText: AppConfig.forgotPasswordNew,
                            helperText: AppConfig.registerPasswordHint,
                            prefixIcon: const Icon(Icons.lock_outline),
                            suffixIcon: IconButton(
                              tooltip: _obscure
                                  ? AppConfig.showPassword
                                  : AppConfig.hidePassword,
                              onPressed: () =>
                                  setState(() => _obscure = !_obscure),
                              icon: Icon(
                                _obscure
                                    ? Icons.visibility_outlined
                                    : Icons.visibility_off_outlined,
                              ),
                            ),
                          ),
                          validator: (value) {
                            if (value == null || value.isEmpty) {
                              return AppConfig.authPasswordRequired;
                            }
                            if (value.length < 12) {
                              return AppConfig.authPasswordTooShort;
                            }
                            return null;
                          },
                        ),
                        const SizedBox(height: AppConfig.spaceMd),
                        FilledButton(
                          onPressed: _busy ? null : _confirm,
                          child: const Text(AppConfig.forgotPasswordConfirm),
                        ),
                      ],
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}
