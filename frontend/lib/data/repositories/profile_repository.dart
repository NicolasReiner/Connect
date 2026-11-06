import '../api/api_client.dart';
import '../dto/account_models.dart';

class SkillsSnapshot {
  const SkillsSnapshot({required this.skills, required this.interests});

  final List<ProfileSkill> skills;
  final List<String> interests;
}

abstract class ProfileRepository {
  Future<Profile> getProfile();

  Future<Profile> updateProfile({
    required String headline,
    required String bio,
    required String timezone,
    required String availability,
    required String avatarUrl,
    required bool openToIntros,
  });

  Future<SkillsSnapshot> getSkills();

  Future<void> replaceSkills(List<ProfileSkill> skills);

  Future<void> replaceInterests(List<String> interests);

  Future<List<Skill>> searchSkills(String query);

  Future<List<Person>> searchMembers(String communityId, String query);
}

class ApiProfileRepository implements ProfileRepository {
  ApiProfileRepository(this._client);

  final ApiClient _client;

  @override
  Future<Profile> getProfile() async =>
      Profile.fromJson(await _client.getObject('/me/profile'));

  @override
  Future<Profile> updateProfile({
    required String headline,
    required String bio,
    required String timezone,
    required String availability,
    required String avatarUrl,
    required bool openToIntros,
  }) async {
    final json = await _client.putObject(
      '/me/profile',
      body: {
        'headline': headline,
        'bio': bio,
        'timezone': timezone,
        'availability': availability,
        'avatar_url': avatarUrl,
        'open_to_intros': openToIntros,
      },
    );
    return Profile.fromJson(json);
  }

  @override
  Future<SkillsSnapshot> getSkills() async {
    final json = await _client.getObject('/me/skills');
    final skills = (json['skills'] as List<dynamic>? ?? const [])
        .whereType<Map>()
        .map((item) => ProfileSkill.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false);
    final interests = (json['interests'] as List<dynamic>? ?? const [])
        .map((item) => item.toString())
        .toList(growable: false);
    return SkillsSnapshot(skills: skills, interests: interests);
  }

  @override
  Future<void> replaceSkills(List<ProfileSkill> skills) async {
    await _client.putObject(
      '/me/skills',
      body: {'skills': skills.map((skill) => skill.toRequestJson()).toList()},
    );
  }

  @override
  Future<void> replaceInterests(List<String> interests) async {
    await _client.putObject('/me/skills', body: {'interests': interests});
  }

  @override
  Future<List<Skill>> searchSkills(String query) async {
    final items = await _client.getList('/skills', query: {'q': query});
    return items
        .whereType<Map>()
        .map((item) => Skill.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false);
  }

  @override
  Future<List<Person>> searchMembers(String communityId, String query) async {
    final items = await _client.getList(
      '/communities/$communityId/members',
      query: {'q': query},
    );
    return items
        .whereType<Map>()
        .map((item) => Person.fromJson(item.cast<String, dynamic>()))
        .toList(growable: false);
  }
}
