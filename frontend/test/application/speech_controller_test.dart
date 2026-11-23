import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:speech_to_text/speech_recognition_error.dart';
import 'package:speech_to_text/speech_recognition_result.dart';

import 'package:connect/application/providers.dart';
import 'package:connect/application/speech_controller.dart';
import 'package:connect/core/config/app_config.dart';

import '../support/fakes.dart';

SpeechRecognitionResult _result(String words, {bool finalResult = false}) =>
    SpeechRecognitionResult([
      SpeechRecognitionWords(words, null, 0.9),
    ], finalResult ? ResultType.finalResult.value : ResultType.partial.value);

void main() {
  late FakeSpeechToText speech;

  ProviderContainer container() => ProviderContainer(
    overrides: [
      speechControllerProvider.overrideWith(
        () => SpeechController(speech: speech),
      ),
    ],
  );

  setUp(() {
    speech = FakeSpeechToText();
  });

  group('SpeechController', () {
    test('start runs a dictation session and listens afterwards', () async {
      final owner = container();
      addTearDown(owner.dispose);

      final controller = owner.read(speechControllerProvider.notifier);

      expect(await controller.start(), isTrue);
      expect(speech.initializeResult, isTrue);
      expect(speech.listenInvoked, isTrue);
      expect(
        owner.read(speechControllerProvider).status,
        SpeechStatus.listening,
      );
    });

    test(
      'start fails with a user error when recognition is unavailable',
      () async {
        speech.initializeResult = false;
        final owner = container();
        addTearDown(owner.dispose);

        final controller = owner.read(speechControllerProvider.notifier);

        expect(await controller.start(), isFalse);
        expect(
          owner.read(speechControllerProvider).status,
          SpeechStatus.failed,
        );
        expect(
          owner.read(speechControllerProvider).error,
          AppConfig.errorSpeechUnavailable,
        );
      },
    );

    test('start fails with a user error when listen throws', () async {
      speech.listenFails = true;
      final owner = container();
      addTearDown(owner.dispose);

      final controller = owner.read(speechControllerProvider.notifier);

      expect(await controller.start(), isFalse);
      expect(owner.read(speechControllerProvider).status, SpeechStatus.failed);
      expect(
        owner.read(speechControllerProvider).error,
        AppConfig.errorSpeechUnavailable,
      );
    });

    test('partial and final results update transcript live', () async {
      final owner = container();
      addTearDown(owner.dispose);

      final controller = owner.read(speechControllerProvider.notifier);
      expect(await controller.start(), isTrue);

      speech.resultListener!(_result('Ich suche'));
      await Future<void>.delayed(Duration.zero);
      expect(owner.read(speechControllerProvider).transcript, 'Ich suche');
      expect(
        owner.read(speechControllerProvider).status,
        SpeechStatus.listening,
      );

      speech.resultListener!(_result('Ich suche UI Design', finalResult: true));
      await Future<void>.delayed(Duration.zero);

      final state = owner.read(speechControllerProvider);
      expect(state.status, SpeechStatus.listening);
      expect(state.transcript, 'Ich suche UI Design');
    });

    test('stop ends a listening session and resets the state', () async {
      final owner = container();
      addTearDown(owner.dispose);

      final controller = owner.read(speechControllerProvider.notifier);
      expect(await controller.start(), isTrue);

      await controller.stop();

      expect(owner.read(speechControllerProvider).status, SpeechStatus.idle);
      expect(speech.stopInvoked, isTrue);
    });

    test('benign recognizer errors end the session without an error', () async {
      for (final code in [
        'error_no_match',
        'error_speech_timeout',
        'error_client',
        'error_busy',
      ]) {
        final owner = container();
        addTearDown(owner.dispose);
        final controller = owner.read(speechControllerProvider.notifier);
        expect(await controller.start(), isTrue);

        // Android reports every error as permanent.
        speech.capturedErrorListener!(SpeechRecognitionError(code, true));

        final state = owner.read(speechControllerProvider);
        expect(state.status, SpeechStatus.idle, reason: code);
        expect(state.error, isNull, reason: code);
      }
    });

    test('real recognizer errors fail with a user error', () async {
      final owner = container();
      addTearDown(owner.dispose);
      final controller = owner.read(speechControllerProvider.notifier);
      expect(await controller.start(), isTrue);

      speech.capturedErrorListener!(
        SpeechRecognitionError('error_permission', true),
      );

      final state = owner.read(speechControllerProvider);
      expect(state.status, SpeechStatus.failed);
      expect(state.error, AppConfig.errorSpeechUnavailable);
    });

    test('errors after the user stopped are ignored', () async {
      final owner = container();
      addTearDown(owner.dispose);
      final controller = owner.read(speechControllerProvider.notifier);
      expect(await controller.start(), isTrue);
      await controller.stop();

      speech.capturedErrorListener!(
        SpeechRecognitionError('error_server_disconnected', true),
      );

      final state = owner.read(speechControllerProvider);
      expect(state.status, SpeechStatus.idle);
      expect(state.error, isNull);
    });

    test('errors after recognized speech end the press quietly', () async {
      final owner = container();
      addTearDown(owner.dispose);
      final controller = owner.read(speechControllerProvider.notifier);
      expect(await controller.start(), isTrue);
      speech.resultListener!(_result('Ich suche UI Design'));

      // An automatic restart in the same press keeps the recognized speech.
      speech.capturedErrorListener!(
        SpeechRecognitionError('error_no_match', true),
      );
      expect(await controller.start(restart: true), isTrue);
      speech.capturedErrorListener!(
        SpeechRecognitionError('error_server_disconnected', true),
      );

      final state = owner.read(speechControllerProvider);
      expect(state.status, SpeechStatus.idle);
      expect(state.error, isNull);
    });

    test('a new press reports real errors again', () async {
      final owner = container();
      addTearDown(owner.dispose);
      final controller = owner.read(speechControllerProvider.notifier);
      expect(await controller.start(), isTrue);
      speech.resultListener!(_result('Hallo'));
      await controller.stop();

      expect(await controller.start(), isTrue);
      speech.capturedErrorListener!(
        SpeechRecognitionError('error_permission', true),
      );

      expect(owner.read(speechControllerProvider).status, SpeechStatus.failed);
    });

    test('stop does nothing while not listening', () async {
      final owner = container();
      addTearDown(owner.dispose);

      final controller = owner.read(speechControllerProvider.notifier);

      await controller.stop();

      expect(owner.read(speechControllerProvider).status, SpeechStatus.idle);
      expect(speech.stopInvoked, isFalse);
    });
  });
}
