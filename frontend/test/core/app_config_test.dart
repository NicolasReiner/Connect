import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:connect/core/config/app_config.dart';

void main() {
  setUpAll(() async {
    await initializeDateFormatting(AppConfig.locale);
  });

  test('builds a Material 3 theme from the central brand colour', () {
    final theme = AppConfig.buildTheme(Brightness.light);

    expect(theme.useMaterial3, isTrue);
    expect(theme.colorScheme.primary, isNotNull);
    expect(theme.colorScheme.error, AppConfig.error);
    expect(theme.scaffoldBackgroundColor, AppConfig.background);
    expect(theme.appBarTheme.centerTitle, isFalse);
  });

  test('maps backend error codes to central German messages', () {
    expect(
      AppConfig.errorForCode('CONSENT_REQUIRED', null),
      AppConfig.consentRequiredError,
    );
    expect(
      AppConfig.errorForCode('RATE_LIMITED', null),
      AppConfig.rateLimitedError,
    );
    expect(
      AppConfig.errorForCode('QUOTA_EXCEEDED', null),
      AppConfig.quotaError,
    );
    expect(
      AppConfig.errorForCode('UNKNOWN', 'Server sagt Nein.'),
      'Server sagt Nein.',
    );
    expect(AppConfig.errorForCode('UNKNOWN', '  '), AppConfig.errorGeneric);
    expect(AppConfig.errorForCode(null, null), AppConfig.errorGeneric);
  });

  test('labels request, intro and consent states in German', () {
    expect(AppConfig.statusLabel('WAITING_FOR_INTRO'), 'Wartet auf Einführung');
    expect(AppConfig.statusLabel('CHAT_ACTIVE'), 'Chat aktiv');
    expect(AppConfig.statusLabel('APPROVED'), 'Bestätigt');
    expect(AppConfig.statusLabel('unbekannt'), 'unbekannt');
    expect(
      AppConfig.consentLabel('profile_processing'),
      AppConfig.consentTypeProfile,
    );
    expect(
      AppConfig.consentDescription('network_processing'),
      AppConfig.consentDescNetwork,
    );
    expect(
      AppConfig.notificationLabel('intro_approved'),
      AppConfig.notificationIntroApproved,
    );
  });

  test('intro texts keep the mutual contact out of the chat', () {
    expect(AppConfig.introApprovalNote, contains('nicht Teil dieses Chats'));
    expect(AppConfig.introApproved, isNot(contains('Der Chat ist offen')));
    expect(AppConfig.chatsEmpty, isNot(contains('dreiseitig')));
  });

  test('speech to text settings live in the central config', () {
    expect(AppConfig.actionVoiceInput, 'Spracheingabe');
    expect(AppConfig.actionStopListening, 'Aufnahme beenden');
    expect(AppConfig.speechLocale, 'de-DE');
    expect(AppConfig.speechContextualPhrases, contains('UI Design'));
    expect(AppConfig.errorSpeechUnavailable, contains('Spracherkennung'));
  });

  test('formats dates and helper strings centrally', () {
    final date = DateTime(2026, 3, 5, 14, 7);

    expect(AppConfig.formatDate(date), '05.03.2026');
    expect(AppConfig.formatDateTime(date), '05.03.2026, 14:07');
    expect(AppConfig.formatTime(date), '14:07');
  });

  test('derives initials and pluralised consent hint', () {
    expect(AppConfig.initials('Alex Demo'), 'AD');
    expect(AppConfig.initials('  Mia  '), 'M');
    expect(AppConfig.initials('   '), '?');
    expect(
      AppConfig.requestAttempt(2, AppConfig.maxRequestAttempts),
      'Versuch 2 von 3',
    );
    expect(AppConfig.consentMissingCount(1), contains('1 erforderliche'));
    expect(
      AppConfig.consentMissingCount(2),
      'Noch 2 erforderliche Einwilligungen offen.',
    );
  });
}
