/// In-memory key/value persistence fallback for non-web environments (such as
/// unit tests running on the Dart VM).
class LocalKvStore {
  LocalKvStore._();

  static final LocalKvStore instance = LocalKvStore._();

  final Map<String, String> _data = {};

  Future<String?> getString(String key) async => _data[key];

  Future<void> setString(String key, String value) async {
    _data[key] = value;
  }

  Future<void> remove(String key) async {
    _data.remove(key);
  }

  Future<void> clear() async {
    _data.clear();
  }
}
