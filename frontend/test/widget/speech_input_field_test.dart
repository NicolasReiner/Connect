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

    expect(find.byIcon(Icons.mic_outlined), findsOneWidget);
    expect(find.byTooltip(AppConfig.actionVoiceInput), findsOneWidget);
  });

  testWidgets('mic button starts and stops a listening session', (
    tester,
  ) async {
    await pumpField(tester);

    await tester.tap(find.byTooltip(AppConfig.actionVoiceInput));
    await tester.pumpAndSettle();

    expect(find.byIcon(Icons.mic), findsOneWidget);
    expect(find.byTooltip(AppConfig.actionStopListening), findsOneWidget);

    await tester.tap(find.byTooltip(AppConfig.actionStopListening));
    await tester.pumpAndSettle();

    expect(find.byIcon(Icons.mic_outlined), findsOneWidget);
  });

  testWidgets('a final transcript is committed into the text field', (
    tester,
  ) async {
    final controller = TextEditingController();
    await pumpField(tester, controller: controller);

    await tester.tap(find.byTooltip(AppConfig.actionVoiceInput));
    await tester.pumpAndSettle();

    expect(
      container.read(speechControllerProvider).status,
      SpeechStatus.listening,
    );

    speech.resultListener!(
      SpeechRecognitionResult([
        SpeechRecognitionWords('Ich suche UI Design Feedback.', null, 0.9),
      ], ResultType.finalResult.value),
    );
    await tester.pumpAndSettle();

    expect(controller.text, 'Ich suche UI Design Feedback.');
  });
}
