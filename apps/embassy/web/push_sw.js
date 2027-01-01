// push_sw.js — browser push service worker (v3.183).
//
// Registered by push_bridge.js under its own scope ("push-sw/"), so it never
// intercepts the app's requests; it only handles push messages. The payload
// is what agent-service (agent/push.go) or an Embassy node (gateway/push.go)
// sends: {title, body, link, tag} — the same text as the inbox row, nothing
// more. apps/web and apps/embassy serve the same file; keep the copies equal. No external scripts.

'use strict';

self.addEventListener('install', function () {
  self.skipWaiting();
});

self.addEventListener('activate', function (event) {
  event.waitUntil(self.clients.claim());
});

self.addEventListener('push', function (event) {
  var data = {};
  try {
    data = event.data ? event.data.json() : {};
  } catch (e) {
    data = {};
  }
  var title = typeof data.title === 'string' && data.title ? data.title : self.location.hostname;
  var options = {
    body: typeof data.body === 'string' ? data.body : '',
    // The tag collapses a redelivered message (the server retries at least
    // once) into the notification already shown.
    tag: typeof data.tag === 'string' && data.tag ? data.tag : undefined,
    renotify: false,
    icon: self.registration.scope.replace(/push-sw\/$/, '') + 'icons/Icon-192.png',
    data: { link: typeof data.link === 'string' ? data.link : '' },
  };
  event.waitUntil(self.registration.showNotification(title, options));
});

// Only same-origin, app-relative links are followed; anything else opens the
// app root.
function targetUrl(link) {
  var root = self.registration.scope.replace(/push-sw\/$/, '');
  if (typeof link !== 'string' || link.charAt(0) !== '/' || link.charAt(1) === '/') {
    return root;
  }
  return new URL(link.replace(/^\//, ''), root).href;
}

self.addEventListener('notificationclick', function (event) {
  event.notification.close();
  var url = targetUrl(event.notification.data && event.notification.data.link);
  event.waitUntil(
    self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then(function (list) {
      for (var i = 0; i < list.length; i++) {
        var client = list[i];
        if (new URL(client.url).origin === self.location.origin && 'focus' in client) {
          return client.focus().then(function (c) {
            return c && 'navigate' in c ? c.navigate(url) : c;
          }).catch(function () {
            return self.clients.openWindow(url);
          });
        }
      }
      return self.clients.openWindow(url);
    })
  );
});
