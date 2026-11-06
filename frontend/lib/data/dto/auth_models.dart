import 'json_helpers.dart';

class User {
  const User({
    required this.id,
    required this.email,
    required this.displayName,
    required this.status,
    required this.locale,
    this.emailVerifiedAt,
    required this.createdAt,
  });

  factory User.fromJson(Map<String, dynamic> json) => User(
    id: jsonString(json['id']),
    email: jsonString(json['email']),
    displayName: jsonString(json['display_name']),
    status: jsonString(json['status']),
    locale: jsonString(json['locale']),
    emailVerifiedAt: jsonDateOrNull(json['email_verified_at']),
    createdAt: jsonDate(json['created_at']),
  );

  final String id;
  final String email;
  final String displayName;
  final String status;
  final String locale;
  final DateTime? emailVerifiedAt;
  final DateTime createdAt;

  bool get verified => emailVerifiedAt != null;

  Map<String, dynamic> toJson() => {
    'id': id,
    'email': email,
    'display_name': displayName,
    'status': status,
    'locale': locale,
    'email_verified_at': emailVerifiedAt?.toIso8601String(),
    'created_at': createdAt.toIso8601String(),
  };
}

class AuthResult {
  const AuthResult({
    this.accessToken,
    this.refreshToken,
    this.tokenType,
    this.accessExpiresAt,
    this.refreshExpiresAt,
    required this.user,
    this.verificationToken,
  });

  factory AuthResult.fromJson(Map<String, dynamic> json) => AuthResult(
    accessToken: jsonStringOrNull(json['access_token']),
    refreshToken: jsonStringOrNull(json['refresh_token']),
    tokenType: jsonStringOrNull(json['token_type']),
    accessExpiresAt: jsonDateOrNull(json['access_expires_at']),
    refreshExpiresAt: jsonDateOrNull(json['refresh_expires_at']),
    user: User.fromJson(jsonMap(json['user'])),
    verificationToken: jsonStringOrNull(json['verification_token']),
  );

  final String? accessToken;
  final String? refreshToken;
  final String? tokenType;
  final DateTime? accessExpiresAt;
  final DateTime? refreshExpiresAt;
  final User user;
  final String? verificationToken;

  bool get hasSession =>
      accessToken != null && accessToken!.isNotEmpty && refreshToken != null;
}
