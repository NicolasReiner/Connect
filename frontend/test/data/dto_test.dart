import 'package:flutter_test/flutter_test.dart';
import 'package:platform/data/dto/account_models.dart';
import 'package:platform/data/dto/auth_models.dart';
import 'package:platform/data/dto/page_result.dart';
import 'package:platform/data/dto/request_models.dart';

void main() {
  group('RequestDetail', () {
    Map<String, dynamic> json({String status = 'WAITING_FOR_INTRO'}) => {
      'id': 'request-1',
      'status': status,
      'text': 'Ich suche Feedback zu UI-Design.',
      'matched_skills': ['UI Design', 'Figma'],
      'mutual_contact': {
        'id': 'contact-1',
        'display_name': 'Sam Kontakt',
        'headline': 'Designerin',
      },
      'target': {'id': 'target-1', 'display_name': 'Mia Ziel'},
      'intro_status': 'PENDING',
      'expires_at': '2026-01-08T12:00:00Z',
      'created_at': '2026-01-01T12:00:00Z',
      'attempts': 1,
    };

    test('parses nested people, skills and state flags', () {
      final detail = RequestDetail.fromJson(json());

      expect(detail.id, 'request-1');
      expect(detail.mutualContact?.displayName, 'Sam Kontakt');
      expect(detail.target?.displayName, 'Mia Ziel');
      expect(detail.matchedSkills, ['UI Design', 'Figma']);
      expect(detail.attempts, 1);
      expect(detail.isWaitingForIntro, isTrue);
      expect(detail.isOpen, isTrue);
      expect(detail.canChat, isFalse);
      expect(detail.expiresAt, isNotNull);
    });

    test('exposes rematch only for recoverable outcomes', () {
      expect(RequestDetail.fromJson(json(status: 'NO_MATCH')).isRematchable, isTrue);
      expect(
        RequestDetail.fromJson(json(status: 'INTRO_DECLINED')).isRematchable,
        isTrue,
      );
      expect(RequestDetail.fromJson(json(status: 'EXPIRED')).isRematchable, isTrue);
      expect(
        RequestDetail.fromJson(json(status: 'CHAT_ACTIVE')).isRematchable,
        isFalse,
      );
    });

    test('chat is available only with an id and active status', () {
      final active = RequestDetail.fromJson({
        ...json(status: 'CHAT_ACTIVE'),
        'chat_id': 'chat-1',
      });
      expect(active.canChat, isTrue);
      expect(active.isChatActive, isTrue);
    });
  });

  test('IntroDetail parses the nested request and reasons', () {
    final detail = IntroDetail.fromJson({
      'id': 'intro-1',
      'status': 'PENDING',
      'request': {
        'id': 'request-1',
        'text': 'Ich suche Feedback.',
        'matched_skills': ['Product'],
      },
      'requester': {'id': 'user-1', 'display_name': 'Alex'},
      'target': {'id': 'user-2', 'display_name': 'Mia'},
      'contact': {'id': 'user-3', 'display_name': 'Sam'},
      'reasons': ['Gemeinsame Verbindung', 'Skill-Match'],
      'expires_at': '2026-01-08T12:00:00Z',
      'created_at': '2026-01-01T12:00:00Z',
    });

    expect(detail.requestId, 'request-1');
    expect(detail.requestText, 'Ich suche Feedback.');
    expect(detail.requester?.displayName, 'Alex');
    expect(detail.target?.displayName, 'Mia');
    expect(detail.contact?.displayName, 'Sam');
    expect(detail.reasons, hasLength(2));
    expect(detail.isPending, isTrue);
    expect(detail.isApproved, isFalse);
  });

  test('consent overview requires both mandatory active consents', () {
    Consent consent(String type, bool active, {bool required = true}) => Consent(
      type: type,
      required: required,
      active: active,
      policyVersion: '2026-01',
    );

    final missing = ConsentOverview(
      policyVersion: '2026-01',
      items: [
        consent('profile_processing', true),
        consent('network_processing', false),
        consent('email_notifications', false, required: false),
      ],
    );
    final complete = ConsentOverview(
      policyVersion: '2026-01',
      items: [
        consent('profile_processing', true),
        consent('network_processing', true),
      ],
    );

    expect(missing.hasRequired, isFalse);
    expect(missing.missingRequiredCount, 1);
    expect(complete.hasRequired, isTrue);
    expect(complete.missingRequiredCount, 0);
  });

  test('AuthResult recognises a complete session and pagination', () {
    final result = AuthResult.fromJson({
      'access_token': 'access',
      'refresh_token': 'refresh',
      'user': {
        'id': 'user-1',
        'email': 'alex@demo.connect',
        'display_name': 'Alex',
        'status': 'active',
        'locale': 'de',
        'created_at': '2026-01-01T12:00:00Z',
      },
    });
    expect(result.hasSession, isTrue);
    expect(result.user.verified, isFalse);

    final page = PageResult<RequestSummary>.fromJson({
      'items': [
        {
          'id': 'request-1',
          'status': 'NO_MATCH',
          'text': 'Hilfe',
          'created_at': '2026-01-01T12:00:00Z',
        },
      ],
      'next_cursor': 'cursor-2',
    }, RequestSummary.fromJson);
    expect(page.items.single.id, 'request-1');
    expect(page.hasMore, isTrue);
  });
}
