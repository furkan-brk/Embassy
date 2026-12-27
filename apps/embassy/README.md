# Embassy paneli

Embassy düğümünün web paneli. Bu klasör yalnız uygulamayı başlatır (`lib/main.dart`); ekranlar `apps/packages/agent_tale_embassy_ui` paketindedir.

```bash
flutter run -d chrome --dart-define=EMBASSY_NODE_URL=https://localhost:8443
flutter test
```

| Klasör | İçeriği |
| --- | --- |
| `lib/` | `main.dart`: uygulamanın girişi |
| `test/` | Panel testleri (kenar çubuğu, anlaşmalar, bildirimler, ayarlar) |
| `plugins/` | Yalnız cüzdanla giriş için gereken küçük eklenti |
| `web/` | Sayfa kabuğu ve simgeler |
