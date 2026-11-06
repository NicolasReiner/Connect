class PageResult<T> {
  const PageResult({required this.items, this.nextCursor});

  factory PageResult.fromJson(
    Map<String, dynamic> json,
    T Function(Map<String, dynamic>) mapper,
  ) {
    final items = json['items'];
    return PageResult<T>(
      items: items is List
          ? items
                .whereType<Map>()
                .map((item) => mapper(item.cast<String, dynamic>()))
                .toList(growable: false)
          : const [],
      nextCursor: _stringOrNull(json['next_cursor']),
    );
  }

  final List<T> items;
  final String? nextCursor;

  bool get hasMore => nextCursor != null && nextCursor!.isNotEmpty;

  static String? _stringOrNull(dynamic value) =>
      value is String && value.isNotEmpty ? value : null;
}
