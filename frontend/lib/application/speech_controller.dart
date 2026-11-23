import 'dart:async';

import 'package:flutter/foundation.dart';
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
  ///
  /// [restart] marks an automatic restart while the button is still held, so
  /// speech recognized earlier in the same press still counts.
  Future<bool> start({bool restart = false}) async {
    if (state.isListening || state.isBusy) {
      return false;
    }
    _stopping = false;
    if (!restart) {
      _recognizedSpeech = false;
    }
    state = const SpeechState(status: SpeechStatus.initializing);
    try {
      final ready = await _speech.initialize(
        onError: _handleError,
        onStatus: _handleStatus,
      );
      if (!ready) {
        debugPrint('speech start failed: initialize returned false');
        _fail();
        return false;
      }
      // listen() is typed as a plain Future and completes with null on
      // Android; a failed start throws (ListenFailedException) instead.
      await _speech.listen(
        onResult: _handleResult,
        listenOptions: _listenOptions,
      );
    } catch (error) {
      debugPrint('speech start failed: $error');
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
    _stopping = true;
    try {
      await _speech.stop();
    } catch (_) {
      // Best effort stop; we still reset UI state.
    }
    if (state.status != SpeechStatus.failed) {
      state = const SpeechState();
    }
  }

  /// True from [stop] until the next press; errors reported meanwhile belong
  /// to a session the user already ended.
  bool _stopping = false;

  /// True once anything was recognized during the current press, including
  /// automatic restarts while the button is held.
  bool _recognizedSpeech = false;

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
    // Android flags every recognizer error as permanent, including the ones
    // that only mean "nothing was understood" or "session already ended".
    // Those end the session quietly; the input widget restarts recognition
    // while the button is still held.
    debugPrint('speech recognition error: ${error.errorMsg}');
    // Android keeps reporting errors after the user released the button or
    // after speech was already recognized; dictation worked, so stay quiet.
    final sessionActive =
        !_stopping &&
        (state.status == SpeechStatus.listening ||
            state.status == SpeechStatus.initializing);
    if (!sessionActive) {
      return;
    }
    if (_recognizedSpeech || _benignErrors.contains(error.errorMsg)) {
      state = state.copyWith(status: SpeechStatus.idle, clearError: true);
      return;
    }
    _fail();
  }

  static const _benignErrors = {
    'error_no_match',
    'error_speech_timeout',
    'error_client',
    'error_busy',
  };

  void _handleResult(SpeechRecognitionResult result) {
    final text = result.recognizedWords.trim();
    if (text.isEmpty) {
      return;
    }
    _recognizedSpeech = true;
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
