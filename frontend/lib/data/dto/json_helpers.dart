Map<String, dynamic> jsonMap(dynamic value) {
  if (value is Map<String, dynamic>) {
    return value;
  }
  if (value is Map) {
    return value.map((key, item) => MapEntry(key.toString(), item));
  }
  return const {};
}

List<dynamic> jsonList(dynamic value) =>
    value is List ? value : const <dynamic>[];

String jsonString(dynamic value, [String fallback = '']) =>
    value is String ? value : fallback;

String? jsonStringOrNull(dynamic value) =>
    value is String && value.isNotEmpty ? value : null;

int jsonInt(dynamic value, [int fallback = 0]) {
  if (value is int) return value;
  if (value is num) return value.toInt();
  return int.tryParse(value?.toString() ?? '') ?? fallback;
}

double jsonDouble(dynamic value, [double fallback = 0]) {
  if (value is double) return value;
  if (value is num) return value.toDouble();
  return double.tryParse(value?.toString() ?? '') ?? fallback;
}

bool jsonBool(dynamic value, [bool fallback = false]) =>
    value is bool ? value : fallback;

DateTime? jsonDateOrNull(dynamic value) {
  if (value is String && value.isNotEmpty) {
    return DateTime.tryParse(value)?.toLocal();
  }
  return null;
}

DateTime jsonDate(dynamic value) =>
    jsonDateOrNull(value) ?? DateTime.fromMillisecondsSinceEpoch(0);

Map<String, String> jsonStringMap(dynamic value) {
  final map = jsonMap(value);
  return map.map((key, item) => MapEntry(key, item?.toString() ?? ''));
}

List<String> jsonStrings(dynamic value) =>
    jsonList(value).map((item) => item.toString()).toList(growable: false);
