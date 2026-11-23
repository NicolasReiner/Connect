import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:speech_to_text/speech_recognition_result.dart';
import 'package:connect/application/providers.dart';
import 'package:connect/application/speech_controller.dart';
import 'package:connect/core/config/app_config.dart';
import 'package:connect/shared/speech_input.dart';

import '../support/fakes.dart';

void main() {
  late FakeSpeechToText speech;
  late ProviderContainer container;

  setUp(() {
    speech = FakeSpeechToText();
    container = ProviderContainer(
      overrides: [
        speechControllerProvider.overrideWith(
          () => SpeechController(speech: speech),
        ),
      ],
    );
  });

  tearDown(() => container.dispose());

  Future<void> pumpField(
    WidgetTester tester, {
    TextEditingController? controller,
  }) async {
    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: MaterialApp(
          home: Scaffold(
            body: SpeechInputField(
              controller: controller ?? TextEditingController(),
              decoration: const InputDecoration(labelText: 'Test'),
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('renders the mic button for speech input', (tester) async {
    await pumpField(tester);

    expect(find.byIcon(Icons.mic_none), findsOneWidget);
    expect(find.byTooltip(AppConfig.actionVoiceInput), findsOneWidget);
  });

  testWidgets('press and hold listens and release stops', (tester) async {
    await pumpField(tester);

    final mic = find.byTooltip(AppConfig.actionVoiceInput);
    final center = tester.getCenter(mic);
    final gesture = await tester.startGesture(center);
    await tester.pumpAndSettle();

    expect(
      container.read(speechControllerProvider).status,
      SpeechStatus.listening,
    );
    expect(find.byIcon(Icons.mic), findsOneWidget);

    await gesture.up();
    await tester.pumpAndSettle();

    expect(container.read(speechControllerProvider).status, SpeechStatus.idle);
    expect(find.byIcon(Icons.mic_none), findsOneWidget);
  });

  testWidgets('holding longer than a long press keeps listening', (
    tester,
  ) async {
    await pumpField(tester);

    final mic = find.byTooltip(AppConfig.actionVoiceInput);
    final gesture = await tester.startGesture(tester.getCenter(mic));
    // Past the TextField's long-press deadline, which used to cancel the tap.
    await tester.pump(const Duration(seconds: 2));
    await tester.pump();

    expect(
      container.read(speechControllerProvider).status,
      SpeechStatus.listening,
    );
    expect(speech.stopInvoked, isFalse);

    await gesture.up();
    await tester.pumpAndSettle();
    expect(speech.stopInvoked, isTrue);
  });

  testWidgets('partial transcript is committed into the text field live', (
    tester,
  ) async {
    final controller = TextEditingController(text: 'Hallo');
    await pumpField(tester, controller: controller);

    final mic = find.byTooltip(AppConfig.actionVoiceInput);
    final gesture = await tester.startGesture(tester.getCenter(mic));
    await tester.pumpAndSettle();

    speech.resultListener!(
      SpeechRecognitionResult([
        SpeechRecognitionWords('Ich suche UI Design', null, 0.9),
      ], ResultType.partial.value),
    );
    await tester.pump();

    expect(controller.text, 'Hallo Ich suche UI Design');

    await gesture.up();
    await tester.pumpAndSettle();
  });
}
