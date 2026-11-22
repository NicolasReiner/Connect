import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:speech_to_text/speech_recognition_error.dart';
import 'package:speech_to_text/speech_recognition_result.dart';
import 'package:speech_to_text/speech_to_text.dart';

import '../core/config/app_config.dart';

/// Lifecycle of a speech recognition session.
enum SpeechStatus { idle, initializing, listening, failed }

/// Snapshot of the speech recognition session of a free text input.
class SpeechState {
  const SpeechState({
    this.status = SpeechStatus.idle,
    this.transcript = '',
    this.error,
  });

  final SpeechStatus status;
  final String transcript;
  final String? error;

  bool get isListening => status == SpeechStatus.listening;
  bool get isBusy => status == SpeechStatus.initializing;

  SpeechState copyWith({
    SpeechStatus? status,
    String? transcript,
    String? error,
    bool clearError = false,
  }) => SpeechState(
    status: status ?? this.status,
    transcript: transcript ?? this.transcript,
    error: clearError ? null : (error ?? this.error),
  );
}

/// Turns spoken language into text for free text inputs such as the warm
/// intro request or the own skills search.
///
/// The recognizer runs on the device via the speech to text platform; no audio
/// leaves the phone for dictation-style recognition.
class SpeechController extends Notifier<SpeechState> {
  SpeechController({SpeechToText? speech}) : _speech = speech ?? SpeechToText();

  final SpeechToText _speech;

  @override
  SpeechState build() {
    ref.onDispose(() => unawaited(_speech.stop()));
    return const SpeechState();
  }

  /// Starts a dictation session and resolves once the recognizer is ready.
  ///
  /// Returns `false` when permission or the recognizer is unavailable; the
  /// state then carries a user readable error.
  Future<bool> start() async {
    if (state.isListening) {
      return false;
    }
    state = state.copyWith(status: SpeechStatus.initializing, clearError: true);
    try {
      final ready = await _speech.initialize(onError: _handleError);
      if (!ready) {
        _fail();
        return false;
      }
      final started = await _speech.listen(
        onResult: _handleResult,
        listenOptions: _listenOptions,
      );
      if (!started) {
        _fail();
        return false;
      }
    } catch (_) {
      _fail();
      return false;
    }
    state = state.copyWith(status: SpeechStatus.listening);
    return true;
  }

  /// Ends the current session and discards a possibly unfinished transcript.
  Future<void> stop() async {
    if (state.status != SpeechStatus.listening) {
      return;
    }
    await _speech.stop();
    state = const SpeechState();
  }

  void clear() {
    state = const SpeechState();
  }

  SpeechListenOptions get _listenOptions => SpeechListenOptions(
    partialResults: true,
    listenMode: ListenMode.dictation,
    localeId: AppConfig.speechLocale,
    contextualPhrases: AppConfig.speechContextualPhrases,
  );

  void _handleError(SpeechRecognitionError error) {
    _fail();
  }

  void _handleResult(SpeechRecognitionResult result) {
    final text = result.recognizedWords.trim();
    if (text.isEmpty || !result.finalResult) {
      return;
    }
    // A final result marks the end of the utterance; keep it as transcript.
    state = SpeechState(status: SpeechStatus.idle, transcript: text);
    unawaited(_speech.stop());
  }

  void _fail() {
    state = SpeechState(
      status: SpeechStatus.failed,
      error: AppConfig.errorSpeechUnavailable,
    );
  }
}
