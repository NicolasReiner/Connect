import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:platform/data/api/api_client.dart';

/// Answers each request with the next queued status code and records the
/// Authorization header it was sent with.
class _ScriptedAdapter implements HttpClientAdapter {
  _ScriptedAdapter(this.statuses);

  final List<int> statuses;
  final List<String?> authHeaders = [];

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<Uint8List>? requestStream,
    Future<void>? cancelFuture,
  ) async {
    authHeaders.add(options.headers['Authorization'] as String?);
    final status = statuses.removeAt(0);
    final body = status == 200
        ? {'ok': true}
        : {
            'error': {'code': 'UNAUTHORIZED', 'message': 'expired'},
          };
    return ResponseBody.fromString(
      jsonEncode(body),
      status,
      headers: {
        Headers.contentTypeHeader: [Headers.jsonContentType],
      },
    );
  }

  @override
  void close({bool force = false}) {}
}

void main() {
  late Dio dio;

  ApiClient clientWith(_ScriptedAdapter adapter) {
    dio = Dio()..httpClientAdapter = adapter;
    return ApiClient(dio: dio)..accessToken = 'old';
  }

  test('retries once with the renewed token after a 401', () async {
    final adapter = _ScriptedAdapter([401, 200]);
    final client = clientWith(adapter);
    var refreshes = 0;
    client.onUnauthorized = () async {
      refreshes++;
      client.accessToken = 'new';
      return 'new';
    };

    final json = await client.getObject('/me');

    expect(json['ok'], isTrue);
    expect(refreshes, 1);
    expect(adapter.authHeaders, ['Bearer old', 'Bearer new']);
  });

  test('gives up when the token cannot be renewed', () async {
    final adapter = _ScriptedAdapter([401]);
    final client = clientWith(adapter)..onUnauthorized = () async => null;

    expect(
      () => client.getObject('/me'),
      throwsA(isA<ApiException>().having((e) => e.statusCode, 'status', 401)),
    );
  });

  test('does not retry a second 401', () async {
    final adapter = _ScriptedAdapter([401, 401]);
    final client = clientWith(adapter)..onUnauthorized = () async => 'new';

    await expectLater(client.getObject('/me'), throwsA(isA<ApiException>()));
    expect(adapter.authHeaders, hasLength(2));
  });

  test('never refreshes for auth endpoints such as a wrong password', () async {
    final adapter = _ScriptedAdapter([401]);
    var refreshes = 0;
    final client = clientWith(adapter)
      ..onUnauthorized = () async {
        refreshes++;
        return 'new';
      };

    await expectLater(
      client.postObject('/auth/login', body: const {}),
      throwsA(isA<ApiException>()),
    );
    expect(refreshes, 0);
  });
}
