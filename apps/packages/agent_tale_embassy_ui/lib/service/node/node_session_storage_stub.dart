// Session storage outside the browser.
import 'node_session_storage.dart';

NodeSessionStorage createBrowserNodeSessionStorage() =>
    MemoryNodeSessionStorage();
