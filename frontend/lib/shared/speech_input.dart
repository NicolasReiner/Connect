import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../application/providers.dart';
import '../application/speech_controller.dart';
import '../core/config/app_config.dart';

/// Text field with a microphone button that turns spoken words into text.
///
/// A finished dictation session commits its transcript into [controller]; the
/// optional [onChanged] callback receives it so callers can react, for example
/// to refresh a skill search.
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
  @override
  Widget build(BuildContext context) {
    final speech = ref.watch(speechControllerProvider);
    ref.listen<SpeechState>(speechControllerProvider, (previous, next) {
      final transcript = next.transcript.trim();
      if (transcript.isEmpty) {
        return;
      }
      _commit(transcript);
    });
    return TextField(
      controller: widget.controller,
      onChanged: widget.onChanged,
      enabled: widget.enabled,
      maxLines: widget.maxLines,
      maxLength: widget.maxLength,
      textCapitalization: widget.textCapitalization,
      decoration: widget.decoration.copyWith(
        suffixIcon: IconButton(
          tooltip: speech.status == SpeechStatus.listening
              ? AppConfig.actionStopListening
              : AppConfig.actionVoiceInput,
          icon: Icon(
            speech.status == SpeechStatus.listening
                ? Icons.mic
                : Icons.mic_outlined,
          ),
          onPressed: _toggleListening,
        ),
      ),
    );
  }

  void _commit(String transcript) {
    final controller = widget.controller;
    controller.value = controller.value.copyWith(
      text: transcript,
      selection: TextSelection.collapsed(offset: transcript.length),
    );
    widget.onChanged?.call(transcript);
  }

  void _toggleListening() {
    final speech = ref.read(speechControllerProvider);
    final controller = ref.read(speechControllerProvider.notifier);
    if (speech.isListening) {
      controller.stop();
    } else {
      controller.start();
    }
  }
}
