/// Pure mapping from server cache families to the frontend's local TTL keys.
/// Kept free of web/auth imports so it can be unit-tested on the VM.
String? cachePrefixForInvalidation(String namespace) {
  switch (namespace) {
    case 'agents':
      return 'agents_';
    case 'trending':
      return 'trending';
    case 'categories':
      return 'categories';
    case 'similar':
      return 'similar_';
    case 'guilds':
      return 'guilds_';
    default:
      return null;
  }
}
