import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:speech_to_text/speech_recognition_result.dart';

import 'package:connect/application/providers.dart';
import 'package:connect/application/speech_controller.dart';
import 'package:connect/core/config/app_config.dart';

import '../support/fakes.dart';

SpeechRecognitionResult _finalResult(String words) => SpeechRecognitionResult([
  SpeechRecognitionWords(words, null, 0.9),
], ResultType.finalResult.value);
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
      expect(speech.listenResult, isTrue);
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

    test(
      'a final result commits the transcript and ends the session',
      () async {
        final owner = container();
        addTearDown(owner.dispose);

        final controller = owner.read(speechControllerProvider.notifier);
        expect(await controller.start(), isTrue);

        speech.resultListener!(_finalResult('Ich suche UI Design Feedback.'));
        await Future<void>.delayed(Duration.zero);

        final state = owner.read(speechControllerProvider);
        expect(state.status, SpeechStatus.idle);
        expect(state.transcript, 'Ich suche UI Design Feedback.');
        expect(speech.stopInvoked, isTrue);
      },
    );

    test('stop ends a listening session and resets the state', () async {
      final owner = container();
      addTearDown(owner.dispose);

      final controller = owner.read(speechControllerProvider.notifier);
      expect(await controller.start(), isTrue);

      await controller.stop();

      expect(owner.read(speechControllerProvider).status, SpeechStatus.idle);
      expect(speech.stopInvoked, isTrue);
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
