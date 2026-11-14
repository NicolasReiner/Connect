import 'package:dio/dio.dart';

import '../../core/config/app_config.dart';

/// Typed API failure with a stable backend error code and a German message.
class ApiException implements Exception {
  const ApiException({
    required this.message,
    this.code,
    this.statusCode,
    this.requestId,
    this.isNetworkError = false,
  });

  factory ApiException.fromDio(DioException error) {
    final response = error.response;
    final data = response?.data;
    if (data is Map) {
      final envelope = data['error'];
      if (envelope is Map) {
        final code = envelope['code']?.toString();
        final message = envelope['message']?.toString();
        return ApiException(
          code: code,
          message: AppConfig.errorForCode(code, message),
          statusCode: response?.statusCode,
          requestId: envelope['request_id']?.toString(),
        );
      }
    }
    final isNetwork =
        error.type == DioExceptionType.connectionError ||
        error.type == DioExceptionType.connectionTimeout ||
        error.type == DioExceptionType.receiveTimeout ||
        error.type == DioExceptionType.sendTimeout;
    if (isNetwork) {
      return const ApiException(
        message: AppConfig.offlineBody,
        isNetworkError: true,
      );
    }
    return ApiException(
      message: AppConfig.errorForCode(null, null),
      statusCode: response?.statusCode,
    );
  }

  final String message;
  final String? code;
  final int? statusCode;
  final String? requestId;
  final bool isNetworkError;

  bool get isUnauthorized => statusCode == 401;

  @override
  String toString() => message;
}

/// Renews the access token after a 401 and returns the new token, or null
/// when the session cannot be renewed.
typedef AccessTokenRefresher = Future<String?> Function();

/// Thin Dio wrapper. Repositories own endpoint paths and DTO mapping.
class ApiClient {
  ApiClient({Dio? dio}) : _dio = dio ?? Dio() {
    _dio.options = BaseOptions(
      baseUrl: AppConfig.apiBaseUrl,
      connectTimeout: const Duration(seconds: 12),
      receiveTimeout: const Duration(seconds: 25),
      contentType: Headers.jsonContentType,
      responseType: ResponseType.json,
      headers: const {'Accept': Headers.jsonContentType},
    );
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          final token = accessToken;
          if (token != null && token.isNotEmpty) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
        onError: (error, handler) {
          handler.reject(error);
        },
      ),
    );
  }

  final Dio _dio;
  String? accessToken;

  /// Set by the session layer. Access tokens are short-lived, so without this
  /// hook every call fails with 401 once the token expires mid-session.
  AccessTokenRefresher? onUnauthorized;

  /// Auth endpoints answer 401 for wrong credentials or a dead refresh token;
  /// retrying them would loop or mask the real error.
  static const _noRefreshPrefix = '/auth/';

  Future<Map<String, dynamic>> getObject(
    String path, {
    Map<String, dynamic>? query,
  }) async => _asObject(await _request('GET', path, query: query));

  Future<List<dynamic>> getList(
    String path, {
    Map<String, dynamic>? query,
  }) async => _asList(await _request('GET', path, query: query));

  Future<Map<String, dynamic>> postObject(
    String path, {
    Object? body,
    Map<String, dynamic>? query,
  }) async => _asObject(await _request('POST', path, body: body, query: query));

  Future<Map<String, dynamic>> putObject(String path, {Object? body}) async =>
      _asObject(await _request('PUT', path, body: body));

  Future<Map<String, dynamic>> patchObject(String path, {Object? body}) async =>
      _asObject(await _request('PATCH', path, body: body));

  Future<void> delete(String path, {Object? body}) async {
    await _request('DELETE', path, body: body);
  }

  Future<dynamic> _request(
    String method,
    String path, {
    Object? body,
    Map<String, dynamic>? query,
  }) async {
    try {
      return await _send(method, path, body: body, query: query);
    } on DioException catch (error) {
      if (!_shouldRefresh(error, path)) {
        throw ApiException.fromDio(error);
      }
      final renewed = await onUnauthorized!();
      if (renewed == null || renewed.isEmpty) {
        throw ApiException.fromDio(error);
      }
      try {
        return await _send(method, path, body: body, query: query);
      } on DioException catch (retryError) {
        throw ApiException.fromDio(retryError);
      }
    }
  }

  Future<dynamic> _send(
    String method,
    String path, {
    Object? body,
    Map<String, dynamic>? query,
  }) async {
    final response = await _dio.request<dynamic>(
      path,
      data: body,
      queryParameters: query,
      options: Options(method: method),
    );
    return response.data;
  }

  bool _shouldRefresh(DioException error, String path) =>
      error.response?.statusCode == 401 &&
      onUnauthorized != null &&
      !path.startsWith(_noRefreshPrefix);

  Map<String, dynamic> _asObject(dynamic data) {
    if (data is Map<String, dynamic>) {
      return data;
    }
    if (data is Map) {
      return data.map((key, value) => MapEntry(key.toString(), value));
    }
    return const {};
  }

  List<dynamic> _asList(dynamic data) {
    if (data is List) {
      return data;
    }
    if (data is Map && data['items'] is List) {
      return data['items'] as List<dynamic>;
    }
    return const [];
  }
}
