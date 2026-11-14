import 'json_helpers.dart';

class Person {
  const Person({
    required this.id,
    required this.displayName,
    this.headline,
    this.avatarUrl,
  });

  factory Person.fromJson(Map<String, dynamic> json) => Person(
    id: jsonString(json['id']),
    displayName: jsonString(json['display_name']),
    headline: jsonStringOrNull(json['headline']),
    avatarUrl: jsonStringOrNull(json['avatar_url']),
  );

  final String id;
  final String displayName;
  final String? headline;
  final String? avatarUrl;
}

class ProfileSkill {
  const ProfileSkill({
    required this.id,
    required this.name,
    required this.level,
    required this.years,
  });

  factory ProfileSkill.fromJson(Map<String, dynamic> json) => ProfileSkill(
    id: jsonString(json['id']),
    name: jsonString(json['name']),
    level: jsonString(json['level'], 'intermediate'),
    years: jsonInt(json['years']),
  );

  final String id;
  final String name;
  final String level;
  final int years;

  Map<String, dynamic> toRequestJson() => {
    'skill_id': id,
    'level': level,
    'years': years,
  };
}

class Skill {
  const Skill({required this.id, required this.name});

  factory Skill.fromJson(Map<String, dynamic> json) =>
      Skill(id: jsonString(json['id']), name: jsonString(json['name']));

  final String id;
  final String name;
}

class Profile {
  const Profile({
    required this.userId,
    required this.displayName,
    required this.headline,
    required this.bio,
    required this.timezone,
    required this.availability,
    required this.avatarUrl,
    required this.openToIntros,
    required this.skills,
    required this.interests,
    required this.updatedAt,
  });

  factory Profile.fromJson(Map<String, dynamic> json) => Profile(
    userId: jsonString(json['user_id']),
    displayName: jsonString(json['display_name']),
    headline: jsonString(json['headline']),
    bio: jsonString(json['bio']),
    timezone: jsonString(json['timezone']),
    availability: jsonString(json['availability']),
    avatarUrl: jsonString(json['avatar_url']),
    openToIntros: jsonBool(json['open_to_intros']),
    skills: jsonList(json['skills'])
        .whereType<Map>()
        .map((item) => ProfileSkill.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false),
    interests: jsonStrings(json['interests']),
    updatedAt: jsonDate(json['updated_at']),
  );

  final String userId;
  final String displayName;
  final String headline;
  final String bio;
  final String timezone;
  final String availability;
  final String avatarUrl;
  final bool openToIntros;
  final List<ProfileSkill> skills;
  final List<String> interests;
  final DateTime updatedAt;

  bool get hasHeadline => headline.trim().isNotEmpty;

  bool get hasSkills => skills.isNotEmpty;

  bool get hasMinimumSetup => hasHeadline && hasSkills;

  Profile copyWith({
    String? headline,
    String? bio,
    String? timezone,
    String? availability,
    String? avatarUrl,
    bool? openToIntros,
    List<ProfileSkill>? skills,
    List<String>? interests,
  }) => Profile(
    userId: userId,
    displayName: displayName,
    headline: headline ?? this.headline,
    bio: bio ?? this.bio,
    timezone: timezone ?? this.timezone,
    availability: availability ?? this.availability,
    avatarUrl: avatarUrl ?? this.avatarUrl,
    openToIntros: openToIntros ?? this.openToIntros,
    skills: skills ?? this.skills,
    interests: interests ?? this.interests,
    updatedAt: updatedAt,
  );
}

class Consent {
  const Consent({
    required this.type,
    required this.required,
    required this.active,
    required this.policyVersion,
    this.grantedAt,
    this.revokedAt,
  });

  factory Consent.fromJson(Map<String, dynamic> json) => Consent(
    type: jsonString(json['type']),
    required: jsonBool(json['required']),
    active: jsonBool(json['active']),
    policyVersion: jsonString(json['policy_version']),
    grantedAt: jsonDateOrNull(json['granted_at']),
    revokedAt: jsonDateOrNull(json['revoked_at']),
  );

  final String type;
  final bool required;
  final bool active;
  final String policyVersion;
  final DateTime? grantedAt;
  final DateTime? revokedAt;

  static const requiredTypes = ['profile_processing', 'network_processing'];
}

class ConsentOverview {
  const ConsentOverview({required this.policyVersion, required this.items});

  factory ConsentOverview.fromJson(Map<String, dynamic> json) =>
      ConsentOverview(
        policyVersion: jsonString(json['policy_version']),
        items: jsonList(json['items'])
            .whereType<Map>()
            .map((item) => Consent.fromJson(item.cast<String, dynamic>()))
            .toList(growable: false),
      );

  final String policyVersion;
  final List<Consent> items;

  bool get hasRequired => Consent.requiredTypes.every(
    (type) => items.any((consent) => consent.type == type && consent.active),
  );

  int get missingRequiredCount => Consent.requiredTypes
      .where(
        (type) =>
            !items.any((consent) => consent.type == type && consent.active),
      )
      .length;
}

class Community {
  const Community({
    required this.id,
    required this.name,
    required this.slug,
    required this.role,
    required this.joinedAt,
  });

  factory Community.fromJson(Map<String, dynamic> json) => Community(
    id: jsonString(json['id']),
    name: jsonString(json['name']),
    slug: jsonString(json['slug']),
    role: jsonString(json['role']),
    joinedAt: jsonDate(json['joined_at']),
  );

  final String id;
  final String name;
  final String slug;
  final String role;
  final DateTime joinedAt;
}

class Connection {
  const Connection({
    required this.id,
    required this.status,
    required this.peer,
    required this.requestedBy,
    required this.trusted,
    required this.createdAt,
    this.acceptedAt,
  });

  factory Connection.fromJson(Map<String, dynamic> json) => Connection(
    id: jsonString(json['id']),
    status: jsonString(json['status']),
    peer: Person.fromJson(jsonMap(json['peer'])),
    requestedBy: jsonString(json['requested_by']),
    trusted: jsonBool(json['trusted']),
    createdAt: jsonDate(json['created_at']),
    acceptedAt: jsonDateOrNull(json['accepted_at']),
  );

  final String id;
  final String status;
  final Person peer;
  final String requestedBy;
  final bool trusted;
  final DateTime createdAt;
  final DateTime? acceptedAt;

  bool get isPending => status == 'pending';

  bool get isAccepted => status == 'accepted';
}

class ConnectionResult {
  const ConnectionResult({
    required this.id,
    required this.status,
    required this.requestedBy,
    required this.createdAt,
  });

  factory ConnectionResult.fromJson(Map<String, dynamic> json) =>
      ConnectionResult(
        id: jsonString(json['id']),
        status: jsonString(json['status']),
        requestedBy: jsonString(json['requested_by']),
        createdAt: jsonDate(json['created_at']),
      );

  final String id;
  final String status;
  final String requestedBy;
  final DateTime createdAt;
}

class ReportResult {
  const ReportResult({
    required this.id,
    required this.targetType,
    required this.targetId,
    required this.status,
    required this.createdAt,
  });

  factory ReportResult.fromJson(Map<String, dynamic> json) => ReportResult(
    id: jsonString(json['id']),
    targetType: jsonString(json['target_type']),
    targetId: jsonString(json['target_id']),
    status: jsonString(json['status']),
    createdAt: jsonDate(json['created_at']),
  );

  final String id;
  final String targetType;
  final String targetId;
  final String status;
  final DateTime createdAt;
}
