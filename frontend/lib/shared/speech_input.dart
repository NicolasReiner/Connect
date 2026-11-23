import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../application/providers.dart';
import '../application/speech_controller.dart';
import '../core/config/app_config.dart';

/// Text field with a press-and-hold microphone button that turns spoken words
/// into text.
///
/// While the button is held, partial recognition results are merged into
/// [controller] live, so speech appears in the corresponding input immediately.
class SpeechInputField extends ConsumerStatefulWidget {
  const SpeechInputField({
    super.key,
    required this.controller,
    required this.decoration,
    this.onChanged,
    this.maxLines = 1,
    this.maxLength,
    this.textCapitalization = TextCapitalization.none,
    this.enabled = true,
  });

  final TextEditingController controller;
  final InputDecoration decoration;
  final ValueChanged<String>? onChanged;
  final int maxLines;
  final int? maxLength;
  final TextCapitalization textCapitalization;
  final bool enabled;

  @override
  ConsumerState<SpeechInputField> createState() => _SpeechInputFieldState();
}

class _SpeechInputFieldState extends ConsumerState<SpeechInputField> {
  bool _pressed = false;
  bool _restarting = false;
  String _baseText = '';

  @override
  Widget build(BuildContext context) {
    final speech = ref.watch(speechControllerProvider);
    ref.listen<SpeechState>(speechControllerProvider, (previous, next) {
      if (next.status == SpeechStatus.failed && next.error != null) {
        if (mounted) {
          ScaffoldMessenger.maybeOf(context)
            ?..hideCurrentSnackBar()
            ..showSnackBar(SnackBar(content: Text(next.error!)));
        }
        return;
      }
      final transcript = next.transcript.trim();
      if (transcript.isNotEmpty) {
        _commit(transcript);
      }
      // If the platform ended recognition while the user is still holding the
      // button, restart so recording continues for the full press duration.
      if (_pressed &&
          !_restarting &&
          next.status == SpeechStatus.idle &&
          next.error == null) {
        _baseText = widget.controller.text;
        _restarting = true;
        ref
            .read(speechControllerProvider.notifier)
            .start(restart: true)
            .whenComplete(() {
              _restarting = false;
            });
      }
    });

    final listening = speech.status == SpeechStatus.listening || _pressed;
    return TextField(
      controller: widget.controller,
      onChanged: widget.onChanged,
      enabled: widget.enabled,
      maxLines: widget.maxLines,
      maxLength: widget.maxLength,
      textCapitalization: widget.textCapitalization,
      decoration: widget.decoration.copyWith(
        suffixIcon: Tooltip(
          message: listening
              ? AppConfig.actionStopListening
              : AppConfig.actionVoiceInput,
          // Raw pointer events instead of a tap gesture: the surrounding
          // TextField's long-press recognizer would otherwise win the gesture
          // arena after ~500 ms and cancel recording mid-sentence.
          child: Listener(
            behavior: HitTestBehavior.opaque,
            onPointerDown: widget.enabled ? (_) => _start() : null,
            onPointerUp: widget.enabled ? (_) => _stop() : null,
            onPointerCancel: widget.enabled ? (_) => _stop() : null,
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: Icon(
                listening ? Icons.mic : Icons.mic_none,
                color: listening ? Theme.of(context).colorScheme.primary : null,
              ),
            ),
          ),
        ),
      ),
    );
  }

  void _commit(String transcript) {
    final base = _baseText.trimRight();
    final text = base.isEmpty ? transcript : '$base $transcript';
    final controller = widget.controller;
    controller.value = controller.value.copyWith(
      text: text,
      selection: TextSelection.collapsed(offset: text.length),
    );
    widget.onChanged?.call(text);
  }

  Future<void> _start() async {
    if (_pressed) return;
    _pressed = true;
    _baseText = widget.controller.text;
    setState(() {});
    final started = await ref.read(speechControllerProvider.notifier).start();
    if (!started && mounted) {
      _pressed = false;
      setState(() {});
    }
  }

  Future<void> _stop() async {
    if (!_pressed) return;
    _pressed = false;
    setState(() {});
    await ref.read(speechControllerProvider.notifier).stop();
  }
}
