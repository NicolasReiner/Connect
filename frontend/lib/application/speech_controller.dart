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
    if (state.isListening || state.isBusy) {
      return false;
    }
    state = const SpeechState(status: SpeechStatus.initializing);
    try {
      final ready = await _speech.initialize(
        onError: _handleError,
        onStatus: _handleStatus,
      );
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
    state = state.copyWith(status: SpeechStatus.listening, clearError: true);
    return true;
  }

  /// Ends the current session. The last transcript remains in the input field;
  /// controller state is reset to idle.
  Future<void> stop() async {
    if (state.status != SpeechStatus.listening &&
        state.status != SpeechStatus.initializing) {
      return;
    }
    try {
      await _speech.stop();
    } catch (_) {
      // Best effort stop; we still reset UI state.
    }
    if (state.status != SpeechStatus.failed) {
      state = const SpeechState();
    }
  }

  void clear() {
    state = const SpeechState();
  }

  SpeechListenOptions get _listenOptions => SpeechListenOptions(
    partialResults: true,
    listenMode: ListenMode.dictation,
    localeId: AppConfig.speechLocale,
    contextualPhrases: AppConfig.speechContextualPhrases,
    pauseFor: const Duration(seconds: 30),
    listenFor: const Duration(seconds: 60),
  );

  void _handleStatus(String status) {
    if (status == SpeechToText.doneStatus ||
        status == SpeechToText.notListeningStatus) {
      if (state.status == SpeechStatus.listening) {
        state = const SpeechState();
      }
    }
  }

  void _handleError(SpeechRecognitionError error) {
    _fail();
  }

  void _handleResult(SpeechRecognitionResult result) {
    final text = result.recognizedWords.trim();
    if (text.isEmpty) {
      return;
    }
    // Live update while the user holds the mic button; the widget merges this
    // into the text field so speech is visible immediately.
    state = state.copyWith(
      status: SpeechStatus.listening,
      transcript: text,
      clearError: true,
    );
  }

  void _fail() {
    state = SpeechState(
      status: SpeechStatus.failed,
      error: AppConfig.errorSpeechUnavailable,
    );
  }
}
