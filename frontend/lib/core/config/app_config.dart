import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

/// Central configuration for the Connect app. All user-visible strings,
/// colours, spacing, URLs and feature flags live here.
abstract final class AppConfig {
  static const platformName = 'Connect';
  static const platformTagline = 'Warme Kontakte statt kalter Akquise.';
  static const locale = 'de_DE';
  static const languageCode = 'de';

  static const apiBaseUrl = String.fromEnvironment(
    'CONNECT_API_URL',
    defaultValue: 'http://localhost:8080/api/v1',
  );
  static const wsBaseUrl = String.fromEnvironment(
    'CONNECT_WS_URL',
    defaultValue: 'ws://localhost:8080/api/v1',
  );
  static const enablePayments = false;
  static const enableWebSockets = true;

  /// Virtual points for agreeing on a price in a chat. Points are not money.
  static const enablePoints = true;
  static const maxOffer = 1000;
  static const maxOfferNoteLength = 280;
  static const demoInviteCode = String.fromEnvironment(
    'CONNECT_DEMO_INVITE',
    defaultValue: 'CONNECT-DEMO',
  );

  static const primary = Color(0xFF0F766E);
  static const primaryDark = Color(0xFF115E59);
  static const surface = Color(0xFFFFFFFF);
  static const background = Color(0xFFF8FAFC);
  static const error = Color(0xFFB91C1C);
  static const success = Color(0xFF15803D);
  static const warning = Color(0xFFB45309);
  static const textPrimary = Color(0xFF0F172A);
  static const textSecondary = Color(0xFF475569);
  static const border = Color(0xFFCBD5E1);
  static const ownBubble = Color(0xFFCCFBF1);
  static const otherBubble = Color(0xFFF1F5F9);

  static const spaceXs = 4.0;
  static const spaceSm = 8.0;
  static const spaceMd = 16.0;
  static const spaceLg = 24.0;
  static const spaceXl = 32.0;
  static const radiusSm = 8.0;
  static const radiusMd = 12.0;
  static const radiusLg = 20.0;
  static const elevationCard = 1.0;
  static const iconSm = 18.0;
  static const iconMd = 24.0;
  static const iconLg = 40.0;
  static const minTouchTarget = 48.0;
  static const maxContentWidth = 720.0;
  static const maxRequestLength = 280;
  static const maxBioLength = 500;
  static const maxHeadlineLength = 120;
  static const messagePollInterval = Duration(seconds: 8);
  static const shortAnimation = Duration(milliseconds: 180);
  static const mediumAnimation = Duration(milliseconds: 320);

  static const datePattern = 'dd.MM.yyyy';
  static const dateTimePattern = 'dd.MM.yyyy, HH:mm';
  static const timePattern = 'HH:mm';
  static const listSeparator = ', ';
  static const skillLevelSeparator = ' · ';
  static const appVersion = '1.0.0';
  static const maxRequestAttempts = 3;

  static const tokenKeyAccess = 'connect_access_token';
  static const tokenKeyRefresh = 'connect_refresh_token';
  static const tokenKeyOnboarding = 'connect_onboarding_complete';

  static ThemeData buildTheme(Brightness brightness) => ThemeData(
    useMaterial3: true,
    brightness: brightness,
    colorScheme: ColorScheme.fromSeed(
      seedColor: primary,
      brightness: brightness,
      error: error,
      surface: surface,
    ),
    scaffoldBackgroundColor: background,
    appBarTheme: const AppBarTheme(
      centerTitle: false,
      elevation: 0,
      backgroundColor: background,
      foregroundColor: textPrimary,
    ),
    cardTheme: CardThemeData(
      elevation: elevationCard,
      margin: EdgeInsets.zero,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(radiusMd),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: surface,
      border: OutlineInputBorder(borderRadius: BorderRadius.circular(radiusMd)),
      contentPadding: const EdgeInsets.symmetric(
        horizontal: spaceMd,
        vertical: spaceMd,
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        minimumSize: const Size(0, minTouchTarget),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(radiusMd),
        ),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        minimumSize: const Size(0, minTouchTarget),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(radiusMd),
        ),
      ),
    ),
    chipTheme: ChipThemeData(
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(radiusLg),
      ),
    ),
  );

  static String formatDate(DateTime value) =>
      DateFormat(datePattern, locale).format(value.toLocal());

  static String formatDateTime(DateTime value) =>
      DateFormat(dateTimePattern, locale).format(value.toLocal());

  static String formatTime(DateTime value) =>
      DateFormat(timePattern, locale).format(value.toLocal());

  // ---------------------------------------------------------------------------
  // Navigation and common actions.
  // ---------------------------------------------------------------------------
  static const navHome = 'Anfrage';
  static const navIntros = 'Einführungen';
  static const navChats = 'Chats';
  static const navNotifications = 'Mitteilungen';
  static const navProfile = 'Profil';
  static const actionSave = 'Speichern';
  static const actionNext = 'Weiter';
  static const actionBack = 'Zurück';
  static const actionSkip = 'Später';
  static const actionCancel = 'Abbrechen';
  static const actionRetry = 'Erneut versuchen';
  static const actionClose = 'Schließen';
  static const actionSend = 'Senden';
  static const actionRefresh = 'Aktualisieren';
  static const actionApprove = 'Ja, vorstellen';
  static const actionDecline = 'Nein, nicht jetzt';
  static const actionRematch = 'Neu suchen';
  static const actionComplete = 'Als erledigt markieren';
  static const actionWithdraw = 'Anfrage zurückziehen';
  static const actionOpenChat = 'Zum Chat';
  static const actionLeaveChat = 'Chat verlassen';
  static const actionLogout = 'Abmelden';
  static const actionDeleteAccount = 'Konto löschen';
  static const actionExport = 'Daten exportieren';
  static const actionGrant = 'Erlauben';
  static const actionRevoke = 'Widerrufen';
  static const actionSearch = 'Suchen';
  static const actionAdd = 'Hinzufügen';
  static const actionRemove = 'Entfernen';
  static const actionMarkAllRead = 'Als gelesen markieren';
  static const actionCopy = 'Kopieren';
  static const actionDone = 'Fertig';
  static const actionEdit = 'Bearbeiten';
  static const actionFinish = 'Fertig';
  static const showPassword = 'Passwort anzeigen';
  static const hidePassword = 'Passwort verbergen';
  static const fieldTimezoneHint = 'Europe/Berlin';
  static const settingsExportReady = 'Export erstellt.';

  // ---------------------------------------------------------------------------
  // Authentication and onboarding.
  // ---------------------------------------------------------------------------
  static const loginTitle = 'Willkommen bei Connect';
  static const loginSubtitle =
      'Finde die passende Person über Menschen, denen du vertraust.';
  static const loginEmail = 'E-Mail-Adresse';
  static const loginPassword = 'Passwort';
  static const loginButton = 'Anmelden';
  static const loginNoAccount = 'Noch kein Konto? Jetzt registrieren';
  static const loginForgotPassword = 'Passwort vergessen?';
  static const registerTitle = 'Konto erstellen';
  static const registerSubtitle =
      'Ein Satz genügt – wir finden den warmen Weg zu deinem Kontakt.';
  static const registerDisplayName = 'Anzeigename';
  static const registerButton = 'Konto erstellen';
  static const registerHasAccount = 'Bereits ein Konto? Anmelden';
  static const registerPasswordHint =
      'Mindestens 12 Zeichen. Verwende keine sensiblen Daten im Profil.';
  static const authEmailRequired = 'Bitte gib deine E-Mail-Adresse ein.';
  static const authEmailInvalid = 'Bitte gib eine gültige E-Mail-Adresse ein.';
  static const authPasswordRequired = 'Bitte gib dein Passwort ein.';
  static const authPasswordTooShort =
      'Das Passwort muss mindestens 12 Zeichen lang sein.';
  static const authNameRequired = 'Bitte gib einen Anzeigenamen ein.';
  static const verifyEmailTitle = 'E-Mail bestätigen';
  static const verifyEmailSubtitle =
      'Wir haben dir einen Bestätigungslink geschickt. Du kannst den Token hier einfügen.';
  static const verifyEmailToken = 'Bestätigungs-Token';
  static const verifyEmailButton = 'E-Mail bestätigen';
  static const verifyEmailSuccess = 'Deine E-Mail-Adresse ist bestätigt.';
  static const verifyEmailDevToken = 'Entwicklungs-Token';
  static const forgotPasswordTitle = 'Passwort zurücksetzen';
  static const forgotPasswordSubtitle =
      'Gib deine E-Mail-Adresse ein. Im Entwicklungsmodus zeigen wir den Reset-Token direkt an.';
  static const forgotPasswordRequest = 'Reset anfordern';
  static const forgotPasswordToken = 'Reset-Token';
  static const forgotPasswordNew = 'Neues Passwort';
  static const forgotPasswordConfirm = 'Passwort ändern';
  static const forgotPasswordSuccess =
      'Dein Passwort wurde geändert. Du kannst dich jetzt anmelden.';

  static const onboardingProfileTitle = 'Dein Profil';
  static const onboardingProfileSubtitle =
      'Zeig anderen, womit du helfen kannst und was du suchst.';
  static const onboardingSkillsTitle = 'Skills & Interessen';
  static const onboardingSkillsSubtitle =
      'Mindestens ein Skill hilft uns, passende Menschen zu finden.';
  static const onboardingConsentTitle = 'Datenschutz & Einwilligungen';
  static const onboardingConsentSubtitle =
      'Du entscheidest, welche Daten wir für was nutzen dürfen. Nichts ist vorausgewählt.';
  static const onboardingNetworkTitle = 'Dein Netzwerk';
  static const onboardingNetworkSubtitle =
      'Warm Intros funktionieren über bestätigte Verbindungen. Du kannst das auch später ergänzen.';
  static const onboardingProgressProfile = 'Profil';
  static const onboardingProgressSkills = 'Skills';
  static const onboardingProgressConsent = 'Datenschutz';
  static const onboardingProgressNetwork = 'Netzwerk';

  static const fieldHeadline = 'Headline';
  static const fieldHeadlineHint = 'z. B. Produktdesignerin & Gründerin';
  static const fieldBio = 'Kurzbio';
  static const fieldBioHint =
      'Womit beschäftigst du dich? Bitte keine sensiblen Informationen.';
  static const fieldTimezone = 'Zeitzone';
  static const fieldAvailability = 'Verfügbarkeit';
  static const fieldAvailabilityHint = 'z. B. Diese Woche, abends';
  static const fieldOpenToIntros = 'Ich bin offen für Warm Intros';
  static const fieldOpenToIntrosHint =
      'Wenn du das deaktivierst, wirst du nicht als Zielperson vorgeschlagen.';
  static const profileSaved = 'Dein Profil wurde gespeichert.';
  static const profileSetupNeeded =
      'Bitte ergänze Headline und mindestens einen Skill.';
  static const profileEditTitle = 'Profil bearbeiten';
  static const profileSkillsTitle = 'Skills';
  static const profileInterestsTitle = 'Interessen';
  static const profileNoSkills = 'Noch keine Skills hinterlegt.';
  static const profileNoInterests = 'Noch keine Interessen hinterlegt.';
  static const profileOpenToIntros = 'Offen für Warm Intros';
  static const profileClosedToIntros = 'Aktuell nicht offen für Warm Intros';
  static const profileEditSkills = 'Skills bearbeiten';
  static const profileSettings = 'Einstellungen';
  static const profileNetwork = 'Netzwerk & Communitys';
  static const profileNoHeadline = 'Noch keine Headline';

  static const skillSearchHint = 'Skill suchen, z. B. UI Design';
  static const skillLevel = 'Level';
  static const skillYears = 'Jahre Erfahrung';
  static const skillLevelBeginner = 'Anfänger:in';
  static const skillLevelIntermediate = 'Fortgeschritten';
  static const skillLevelExpert = 'Expert:in';
  static const skillEmptySearch = 'Keine Skills gefunden.';
  static const skillSelectFirst =
      'Bitte wähle zuerst einen Skill aus der Suche.';
  static const skillAlreadyAdded = 'Dieser Skill ist bereits hinzugefügt.';
  static const interestsHint = 'Interessen als Freitext, durch Komma getrennt';
  static const interestsLabel = 'Interessen';
  static const skillsSaved = 'Deine Skills wurden gespeichert.';
  static const skillsRequired = 'Bitte füge mindestens einen Skill hinzu.';

  // Speech to text (Spracheingabe) for free text inputs such as the warm
  // intro request or the own skills search.
  static const actionVoiceInput = 'Spracheingabe';
  static const actionStopListening = 'Aufnahme beenden';
  static const speechLocale = 'de-DE';
  static const speechContextualPhrases = <String>[
    'UI Design',
    'Product Management',
    'Finanzierung',
    'Gründung',
    'UX',
    'Figma',
    'React',
    'Backend',
    'Marketing',
  ];
  static const errorSpeechUnavailable =
      'Die Spracherkennung ist derzeit nicht verfügbar. Bitte gib deinen Text ein.';

  static const consentRequiredBadge = 'Erforderlich';
  static const consentOptionalBadge = 'Optional';
  static const consentActive = 'Aktiv';
  static const consentInactive = 'Nicht erteilt';
  static const consentRequiredMissing =
      'Ohne die beiden erforderlichen Einwilligungen kannst du keine Anfrage stellen.';
  static const consentPolicyVersion = 'Policy-Version';
  static const consentNote =
      'Du kannst Einwilligungen jederzeit in den Einstellungen widerrufen. Ein Widerruf stoppt neue Matches; laufende Intros werden abgebrochen.';
  static const consentGrantFailed =
      'Die Einwilligung konnte nicht gespeichert werden.';
  static const consentRevokeFailed =
      'Die Einwilligung konnte nicht widerrufen werden.';
  static const consentUpdated = 'Deine Einwilligungen wurden aktualisiert.';
  static const consentTypeProfile = 'Profil & Skills für Matching';
  static const consentDescProfile =
      'Wir verarbeiten dein Profil und deine Skills, um passende Kontakte zu finden.';
  static const consentTypeNetwork = 'Verbindungen für Mutual Contacts';
  static const consentDescNetwork =
      'Wir nutzen deine bestätigten Verbindungen, um gemeinsame Kontakte zu ermitteln.';
  static const consentTypeEmail = 'E-Mail-Benachrichtigungen';
  static const consentDescEmail =
      'Optional: Wir informieren dich per E-Mail über Einführungen und Chats.';
  static const consentTypeDiscoverability = 'Auffindbarkeit im Verzeichnis';
  static const consentDescDiscoverability =
      'Optional: Andere Community-Mitglieder können dich im Verzeichnis finden.';
  static const consentPrivacyLink = 'Datenschutzerklärung lesen';
  static const consentPrivacyTitle = 'Datenschutzerklärung (Kurzfassung)';
  static const consentPrivacyBody =
      'Connect nutzt dein Profil ausschließlich für Matching und Warm Intros innerhalb deiner Community. '
      'Wir geben keine Daten an Dritte oder KI-Anbieter weiter. Anliegen-Texte sehen nur du, dein '
      'gemeinsamer Kontakt und nach Zustimmung die Zielperson. Du kannst Daten exportieren oder dein '
      'Konto löschen. Es werden keine besonderen Kategorien personenbezogener Daten nach Art. 9 DSGVO '
      'abgefragt; bitte schreibe keine sensiblen Informationen in Freitextfelder.';

  static const networkJoinTitle = 'Community beitreten';
  static const networkInviteCode = 'Einladungscode';
  static const networkJoinButton = 'Community beitreten';
  static const networkJoined = 'Du bist der Community beigetreten.';
  static const networkNoCommunities =
      'Du bist noch in keiner Community. Tritt mit einem Einladungscode bei.';
  static const networkCommunities = 'Meine Communitys';
  static const networkConnections = 'Meine Verbindungen';
  static const networkPending = 'Offene Anfragen';
  static const networkNoConnections =
      'Noch keine Verbindungen. Suche Mitglieder und frage eine Verbindung an.';
  static const networkNoPending = 'Keine offenen Verbindungsanfragen.';
  static const networkSearchMembers = 'Mitglieder suchen';
  static const networkMembersEmpty = 'Keine Mitglieder gefunden.';
  static const networkInvite = 'Verbinden';
  static const networkInviteSent = 'Verbindungsanfrage gesendet.';
  static const networkAccept = 'Annehmen';
  static const networkDecline = 'Ablehnen';
  static const networkAccepted = 'Verbindung bestätigt.';
  static const networkDeclined = 'Verbindungsanfrage abgelehnt.';
  static const networkRemove = 'Verbindung entfernen';
  static const networkRemoved = 'Verbindung entfernt.';
  static const networkBlocked = 'Person blockiert.';
  static const networkBlock = 'Blockieren';
  static const networkReport = 'Melden';
  static const networkReportReason = 'Grund der Meldung';
  static const networkReportHint = 'Was ist vorgefallen?';
  static const networkReportSent = 'Meldung wurde aufgenommen.';
  static const networkPendingBadge = 'Ausstehend';
  static const networkConnectedBadge = 'Verbunden';
  static const networkSelectCommunity = 'Community auswählen';
  static const networkBlockedTitle = 'Blockierte Person';
  static const networkBlockHint =
      'Blockierte Personen werden nie als Ziel oder Kontakt vorgeschlagen. Bestehende Chats werden geschlossen.';

  // ---------------------------------------------------------------------------
  // Home / requests.
  // ---------------------------------------------------------------------------
  static const homeGreeting = 'Wen suchst du?';
  static const homeSubtitle =
      'Beschreibe dein Anliegen in einem Satz. Wir finden eine passende Person über deinen gemeinsamen Kontakt.';
  static const homeRequestLabel = 'Dein Anliegen';
  static const homeRequestHint =
      'Ich suche Feedback zu UI-Design für eine App.';
  static const homeCommunityLabel = 'Community';
  static const homeSubmit = 'Warme Einführung finden';
  static const homeExamples = 'Beispiele';
  static const homeExampleOne = 'Ich suche jemanden für UI-Design-Feedback.';
  static const homeExampleTwo =
      'Ich brauche Hilfe beim Einstieg in Product Management.';
  static const homeExampleThree =
      'Ich suche Erfahrungsaustausch zu Gründung und Finanzierung.';
  static const homeValidationEmpty = 'Bitte beschreibe dein Anliegen.';
  static const homeValidationTooLong =
      'Bitte kürze dein Anliegen auf 280 Zeichen.';
  static const homeValidationCommunity = 'Bitte wähle eine Community.';
  static const homeConsentMissingTitle = 'Einwilligungen fehlen';
  static const homeConsentMissingBody =
      'Für Matching brauchen wir beide erforderlichen Einwilligungen. Du kannst sie jetzt erteilen.';
  static const homeConsentMissingAction = 'Einwilligungen verwalten';
  static const homeNoCommunitiesTitle = 'Noch keine Community';
  static const homeNoCommunitiesBody =
      'Warm Intros finden innerhalb geschlossener Communitys statt. Tritt zuerst mit einem Einladungscode bei.';
  static const homeNoCommunitiesAction = 'Community beitreten';
  static const homeRequestsTitle = 'Meine Anfragen';
  static const homeNoRequests = 'Du hast noch keine Anfragen gestellt.';
  static const homeLoading = 'Wir suchen einen warmen Kontakt …';
  static const homeCreated = 'Deine Anfrage wird geprüft.';

  static const requestStatusTitle = 'Anfrage-Status';
  static const requestYourRequest = 'Dein Anliegen';
  static const requestMatchedSkills = 'Passende Skills';
  static const requestContactTitle = 'Dein gemeinsamer Kontakt';
  static const requestContactPending =
      'entscheidet, ob sie oder er euch vorstellt.';
  static const requestTargetHiddenTitle = 'Zielperson bleibt verborgen';
  static const requestTargetHiddenBody =
      'Aus Datenschutzgründen zeigen wir die Zielperson erst nach der Zustimmung deines gemeinsamen Kontakts.';
  static const requestTargetTitle = 'Zielperson';
  static const requestChatReady = 'Der Chat ist offen.';
  static const requestExpires = 'Entscheidung bis';
  static const requestAttempts = 'Versuch';
  static const requestNoMatchTitle = 'Noch kein Treffer';
  static const requestNoMatchBody =
      'Wir haben noch keine passende Person mit gemeinsamem Kontakt gefunden. Formuliere dein Anliegen konkreter oder erweitere dein Netzwerk.';
  static const requestDeclinedTitle = 'Einführung abgelehnt';
  static const requestDeclinedBody =
      'Dein Kontakt konnte die Einführung gerade nicht übernehmen. Du kannst es mit einer anderen Person versuchen.';
  static const requestExpiredTitle = 'Einführung abgelaufen';
  static const requestExpiredBody =
      'Die Entscheidungsfrist ist abgelaufen. Du kannst einen neuen Versuch starten.';
  static const requestCompletedTitle = 'Erledigt';
  static const requestCompletedBody =
      'Du hast diese Anfrage als erledigt markiert.';
  static const requestCancelledTitle = 'Abgebrochen';
  static const requestCancelledBody = 'Du hast diese Anfrage zurückgezogen.';
  static const requestClosedByTargetTitle = 'Von Zielperson beendet';
  static const requestClosedByTargetBody =
      'Die Zielperson hat den Chat verlassen. Die Vermittlung ist beendet.';
  static const requestWaitingBody =
      'Dein gemeinsamer Kontakt entscheidet, ob die Einführung stattfindet. Die Zielperson bleibt bis dahin verborgen.';
  static const requestMatchingBody =
      'Wir prüfen gerade, wer über dein Netzwerk helfen kann.';
  static const requestActionCancelConfirm =
      'Möchtest du diese Anfrage wirklich zurückziehen?';
  static const requestCancelSuccess = 'Anfrage zurückgezogen.';
  static const requestCompleteSuccess = 'Anfrage als erledigt markiert.';
  static const requestRematchSuccess = 'Neue Suche gestartet.';
  static const requestRematchLimit =
      'Die maximale Anzahl an Versuchen ist erreicht.';
  static const requestListEmpty = 'Keine Anfragen vorhanden.';

  // ---------------------------------------------------------------------------
  // Intros.
  // ---------------------------------------------------------------------------
  static const introInboxTitle = 'Einführungs-Inbox';
  static const introInboxSubtitle = 'Du entscheidest, wen du wem vorstellst.';
  static const introInboxEmpty =
      'Keine offenen Einführungsanfragen. Sobald jemand über dich vermittelt werden kann, erscheint es hier.';
  static const introFrom = 'möchte';
  static const introTarget = 'kennenlernen';
  static const introDetailTitle = 'Einführung entscheiden';
  static const introRequester = 'Anfragende Person';
  static const introTargetPerson = 'Zielperson';
  static const introRequestText = 'Anliegen';
  static const introReasons = 'Warum dieser Match?';
  static const introMatchedSkills = 'Passende Skills';
  static const introExpires = 'Entscheidung bis';
  static const introApproved =
      'Einführung bestätigt. Die beiden können jetzt direkt miteinander schreiben.';
  static const introDeclined = 'Einführung abgelehnt.';
  static const introAlreadyDecided =
      'Diese Einführung wurde bereits entschieden.';
  static const introDecisionPending = 'Wartet auf deine Entscheidung';
  static const introDecisionApproved = 'Du hast die Einführung bestätigt';
  static const introDecisionDeclined = 'Du hast die Einführung abgelehnt';
  static const introDecisionExpired = 'Die Einführung ist abgelaufen';
  static const introDeclineDialogTitle = 'Einführung ablehnen';
  static const introDeclineDialogBody =
      'Der Grund wird nicht an die anfragende Person weitergegeben. Du kannst ihn leer lassen.';
  static const introDeclineReason = 'Grund (optional)';
  static const introApprovalNote =
      'Mit der Zustimmung entsteht ein Chat zwischen der anfragenden Person und der Zielperson. Du bist nicht Teil dieses Chats.';
  static const introTargetLeaves = 'Kein Interesse — Chat verlassen';
  static const introNoLongerAvailable =
      'Diese Einführung ist nicht mehr verfügbar.';

  // ---------------------------------------------------------------------------
  // Chats and notifications.
  // ---------------------------------------------------------------------------
  static const chatsTitle = 'Chats';
  static const chatsEmpty =
      'Noch keine Chats. Sobald eine Einführung bestätigt wird, öffnet sich hier euer Chat.';
  static const chatTitle = 'Warm Intro';
  static const chatParticipants = 'Teilnehmende';
  static const chatComposerHint = 'Nachricht schreiben …';
  static const chatClosedBanner =
      'Dieser Chat ist geschlossen. Du kannst die Nachrichten weiter lesen.';
  static const chatCompletedBanner =
      'Diese Anfrage wurde als erledigt markiert. Der Chat ist schreibgeschützt.';
  static const chatLeaveConfirm =
      'Möchtest du den Chat wirklich verlassen? Danach kannst du keine neuen Nachrichten mehr senden.';
  static const chatLeft = 'Du hast den Chat verlassen.';
  static const chatEmptyMessages = 'Noch keine Nachrichten. Schreib die erste!';
  static const chatSystemMessage = 'Systemnachricht';
  static const chatSendFailed = 'Nachricht konnte nicht gesendet werden.';
  static const chatLoadFailed = 'Chat konnte nicht geladen werden.';
  static const chatUnread = 'ungelesen';
  static const chatRequestContext = 'Anliegen';
  static const chatLeaveAction = 'Chat verlassen';
  static const chatYou = 'Du';

  // Deals in chats (virtual points).
  static const pointsUnit = 'Punkte';
  static const pointsTitle = 'Punkte';
  static const pointsAvailable = 'Verfügbar';
  static const pointsReserved = 'Reserviert';
  static const pointsExplainer =
      'Punkte sind virtuell und kein Geld. Mit ihnen vereinbart ihr im Chat einen Preis für Hilfe.';
  static const dealNone = 'Noch kein Preis vereinbart.';
  static const dealOwnOffer = 'Dein Angebot wartet auf Antwort';
  static const dealIncomingOffer = 'Neues Angebot';
  static const dealAcceptedLabel =
      'Auftrag angenommen — Punkte sind reserviert';
  static const dealDeclinedLabel = 'Angebot abgelehnt';
  static const dealWithdrawnLabel = 'Angebot zurückgezogen';
  static const dealCompletedLabel = 'Auftrag abgeschlossen';
  static const dealCancelledLabel = 'Auftrag abgelehnt';
  static const actionOffer = 'Preis vorschlagen';
  static const actionCounterOffer = 'Gegenangebot';
  static const actionAcceptOffer = 'Annehmen';
  static const actionDeclineOffer = 'Angebot ablehnen';
  static const actionWithdrawOffer = 'Zurückziehen';
  static const actionCompleteJob = 'Auftrag abschließen';
  static const actionDeclineJob = 'Auftrag ablehnen';
  static const offerAmountLabel = 'Punkte';
  static const offerNoteLabel = 'Notiz (optional)';
  static const offerSubmit = 'Angebot senden';
  static const offerAmountInvalid =
      'Bitte gib eine ganze Zahl von 1 bis $maxOffer ein.';
  static const offerNoteTooLong =
      'Die Notiz darf höchstens $maxOfferNoteLength Zeichen haben.';
  static const completeJobConfirm =
      'Die reservierten Punkte gehen an dein Gegenüber und der Chat wird geschlossen.';
  static const completeChatConfirm =
      'Es gibt keinen angenommenen Auftrag, daher werden keine Punkte übertragen. Der Chat wird geschlossen.';
  static const declineJobConfirm =
      'Der Chat wird geschlossen. Reservierte Punkte gehen an die anfragende Person zurück.';
  static const insufficientPointsError = 'Dafür reichen die Punkte nicht aus.';
  static const dealInProgressError =
      'Es läuft ein angenommener Auftrag. Schließe ihn im Chat ab oder lass ihn vom Gegenüber ablehnen.';
  static const offerNotOpenError = 'Dieses Angebot ist nicht mehr offen.';
  static const notificationDealOffered = 'Neues Preisangebot';
  static const notificationDealAccepted = 'Angebot angenommen';
  static const notificationDealDeclined = 'Angebot abgelehnt';
  static const notificationDealCompleted = 'Auftrag abgeschlossen';

  static String pointsAmount(int amount) => '$amount $pointsUnit';

  static String pointsShortfall(int balance) =>
      'Du hast nur ${pointsAmount(balance)}.';

  static String dealStatusLabel(String status) {
    switch (status) {
      case 'ACCEPTED':
        return dealAcceptedLabel;
      case 'DECLINED':
        return dealDeclinedLabel;
      case 'WITHDRAWN':
        return dealWithdrawnLabel;
      case 'COMPLETED':
        return dealCompletedLabel;
      case 'CANCELLED':
        return dealCancelledLabel;
      default:
        return dealIncomingOffer;
    }
  }

  static const notificationsTitle = 'Mitteilungen';
  static const notificationsEmpty = 'Keine Mitteilungen vorhanden.';
  static const notificationsUnread = 'ungelesen';
  static const notificationsMarkedRead = 'Als gelesen markiert.';
  static const notificationIntroCreated = 'Neue Einführungsanfrage';
  static const notificationIntroApproved = 'Einführung bestätigt';
  static const notificationIntroDeclined = 'Einführung abgelehnt';
  static const notificationIntroExpired = 'Einführung abgelaufen';
  static const notificationChatStarted = 'Chat gestartet';
  static const notificationChatClosed = 'Chat geschlossen';
  static const notificationConsentRevoked = 'Einwilligung widerrufen';

  // ---------------------------------------------------------------------------
  // Settings and privacy.
  // ---------------------------------------------------------------------------
  static const settingsTitle = 'Einstellungen';
  static const settingsConsents = 'Datenschutz & Einwilligungen';
  static const settingsAccount = 'Konto';
  static const settingsExportTitle = 'Datenexport';
  static const settingsExportBody =
      'Du erhältst eine JSON-Datei mit deinem Profil, deinen Skills, Einwilligungen, Verbindungen, Anfragen, Intros und eigenen Nachrichten.';
  static const settingsExportFailed = 'Export konnte nicht geladen werden.';
  static const settingsDeleteTitle = 'Konto löschen';
  static const settingsDeleteBody =
      'Dein Profil und deine eigenen Nachrichten werden anonymisiert. Einwilligungen und Audit-Daten können aus rechtlichen Gründen pseudonymisiert aufbewahrt werden. Diese Aktion kann nicht rückgängig gemacht werden.';
  static const settingsDeleteConfirm = 'Konto endgültig löschen';
  static const settingsDeleteCancel = 'Konto behalten';
  static const settingsDeleteSuccess = 'Dein Konto wurde gelöscht.';
  static const settingsLogoutConfirm = 'Möchtest du dich abmelden?';
  static const settingsVersion = 'Version';
  static const settingsAbout =
      'Connect ist ein Prototyp für warme Einführungen in geschlossenen Netzwerken. Keine kalte Akquise, keine Weitergabe an Dritte.';
  static const settingsPrivacyPolicy = 'Datenschutzerklärung';
  static const settingsImprint = 'Impressum';
  static const settingsImprintBody =
      'Connect — Software-Praktikum WS 2026/27. Verantwortlich für den Prototyp ist das Projektteam.';
  static const settingsAboutTitle = 'Über Connect';

  // ---------------------------------------------------------------------------
  // Generic states and errors.
  // ---------------------------------------------------------------------------
  static const loading = 'Wird geladen …';
  static const errorTitle = 'Etwas ist schiefgelaufen';
  static const errorGeneric =
      'Bitte versuche es erneut. Wenn das Problem bleibt, melde dich später noch einmal an.';
  static const emptyTitle = 'Noch nichts vorhanden';
  static const offlineTitle = 'Keine Verbindung';
  static const offlineBody =
      'Bitte prüfe deine Internetverbindung und versuche es erneut.';
  static const unauthorized =
      'Deine Sitzung ist abgelaufen. Bitte melde dich erneut an.';
  static const forbidden = 'Du darfst diese Aktion nicht ausführen.';
  static const notFound = 'Der Inhalt wurde nicht gefunden.';
  static const validationError = 'Bitte überprüfe deine Eingaben.';
  static const consentRequiredError =
      'Für das Matching sind beide erforderlichen Einwilligungen nötig.';
  static const quotaError =
      'Du hast das Limit erreicht. Bitte versuche es später erneut.';
  static const noMatchError =
      'Wir haben noch keine passende Person mit gemeinsamem Kontakt gefunden.';
  static const introAlreadyDecidedError =
      'Diese Einführung wurde bereits entschieden.';
  static const introExpiredError = 'Diese Einführung ist abgelaufen.';
  static const rateLimitedError =
      'Zu viele Anfragen. Bitte warte einen Moment.';
  static const userExistsError =
      'Diese E-Mail-Adresse ist bereits registriert.';
  static const invalidCredentialsError =
      'E-Mail oder Passwort ist nicht korrekt.';
  static const emailNotVerifiedError =
      'Bitte bestätige zuerst deine E-Mail-Adresse.';
  static const invalidInviteError = 'Der Einladungscode ist ungültig.';
  static const chatClosedError = 'Dieser Chat ist geschlossen.';
  static const alreadyMemberError =
      'Du bist bereits Mitglied dieser Community.';
  static const alreadyConnectedError =
      'Zwischen euch besteht bereits eine Verbindung oder Einladung.';
  static const blockedError = 'Diese Aktion ist nicht möglich.';
  static const successGeneric = 'Erledigt.';

  static String errorForCode(String? code, String? fallback) {
    switch (code) {
      case 'VALIDATION_ERROR':
        return validationError;
      case 'CONSENT_REQUIRED':
        return consentRequiredError;
      case 'QUOTA_EXCEEDED':
      case 'RATE_LIMITED':
        return code == 'RATE_LIMITED' ? rateLimitedError : quotaError;
      case 'NO_MATCH':
        return noMatchError;
      case 'INTRO_ALREADY_DECIDED':
        return introAlreadyDecidedError;
      case 'INTRO_EXPIRED':
        return introExpiredError;
      case 'UNAUTHORIZED':
        return unauthorized;
      case 'FORBIDDEN':
        return forbidden;
      case 'NOT_FOUND':
        return notFound;
      case 'USER_EXISTS':
        return userExistsError;
      case 'INVALID_CREDENTIALS':
        return invalidCredentialsError;
      case 'EMAIL_NOT_VERIFIED':
        return emailNotVerifiedError;
      case 'INVALID_INVITE':
        return invalidInviteError;
      case 'CHAT_CLOSED':
        return chatClosedError;
      case 'ALREADY_MEMBER':
        return alreadyMemberError;
      case 'ALREADY_CONNECTED':
        return alreadyConnectedError;
      case 'BLOCKED':
        return blockedError;
      case 'INSUFFICIENT_POINTS':
        return insufficientPointsError;
      case 'DEAL_IN_PROGRESS':
        return dealInProgressError;
      case 'OFFER_NOT_OPEN':
        return offerNotOpenError;
      default:
        return fallback?.trim().isNotEmpty == true ? fallback! : errorGeneric;
    }
  }

  static String statusLabel(String status) {
    switch (status) {
      case 'SUBMITTED':
        return 'Eingereicht';
      case 'MATCHING':
        return 'Suche läuft';
      case 'WAITING_FOR_INTRO':
        return 'Wartet auf Einführung';
      case 'NO_MATCH':
        return 'Kein Treffer';
      case 'INTRO_DECLINED':
        return 'Einführung abgelehnt';
      case 'EXPIRED':
        return 'Abgelaufen';
      case 'CHAT_ACTIVE':
        return 'Chat aktiv';
      case 'COMPLETED':
        return 'Erledigt';
      case 'CLOSED_BY_TARGET':
        return 'Von Zielperson beendet';
      case 'CANCELLED':
        return 'Abgebrochen';
      case 'PENDING':
        return 'Wartet auf Entscheidung';
      case 'APPROVED':
        return 'Bestätigt';
      case 'DECLINED':
        return 'Abgelehnt';
      case 'active':
        return 'Aktiv';
      case 'closed':
        return 'Geschlossen';
      case 'completed':
        return 'Erledigt';
      case 'pending':
        return 'Ausstehend';
      case 'accepted':
        return 'Verbunden';
      case 'declined':
        return 'Abgelehnt';
      case 'requester':
        return 'Anfragende Person';
      case 'target':
        return 'Zielperson';
      case 'contact':
        return 'Gemeinsamer Kontakt';
      case 'beginner':
        return skillLevelBeginner;
      case 'intermediate':
        return skillLevelIntermediate;
      case 'expert':
        return skillLevelExpert;
      default:
        return status;
    }
  }

  static String consentLabel(String type) {
    switch (type) {
      case 'profile_processing':
        return consentTypeProfile;
      case 'network_processing':
        return consentTypeNetwork;
      case 'email_notifications':
        return consentTypeEmail;
      case 'profile_discoverability':
        return consentTypeDiscoverability;
      default:
        return type;
    }
  }

  static String consentDescription(String type) {
    switch (type) {
      case 'profile_processing':
        return consentDescProfile;
      case 'network_processing':
        return consentDescNetwork;
      case 'email_notifications':
        return consentDescEmail;
      case 'profile_discoverability':
        return consentDescDiscoverability;
      default:
        return '';
    }
  }

  static String notificationLabel(String type) {
    switch (type) {
      case 'intro_created':
        return notificationIntroCreated;
      case 'intro_approved':
        return notificationIntroApproved;
      case 'intro_declined':
        return notificationIntroDeclined;
      case 'intro_expired':
        return notificationIntroExpired;
      case 'chat_started':
        return notificationChatStarted;
      case 'chat_closed':
        return notificationChatClosed;
      case 'consent_revoked':
        return notificationConsentRevoked;
      case 'deal_offered':
        return notificationDealOffered;
      case 'deal_accepted':
        return notificationDealAccepted;
      case 'deal_declined':
        return notificationDealDeclined;
      case 'deal_completed':
        return notificationDealCompleted;
      default:
        return type;
    }
  }

  static String initials(String name) {
    final parts = name.trim().split(RegExp(r'\s+'));
    if (parts.isEmpty || parts.first.isEmpty) {
      return '?';
    }
    final first = parts.first.characters.first;
    final last = parts.length > 1 ? parts.last.characters.first : '';
    return '$first$last'.toUpperCase();
  }

  static String requestAttempt(int attempt, int max) =>
      '$requestAttempts $attempt von $max';

  static String introInboxLine(String requester, String target) =>
      '$requester $introFrom $target $introTarget';

  static String consentMissingCount(int count) =>
      'Noch $count erforderliche Einwilligung${count == 1 ? '' : 'en'} offen.';
}
