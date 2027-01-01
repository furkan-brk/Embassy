// push_bridge.js — window.agentTalePush, the browser half of push
// notifications (v3.183). Dart calls it through dart:js_interop
// (agent_tale_core lib/push/browser_push_web.dart). Every function resolves
// to a string so the Dart side stays simple. Permission is only ever asked
// inside subscribe(), which the app calls from a click — never on load.
// apps/web and apps/embassy serve the same file; keep the copies equal.

(function () {
  'use strict';

  var SW_URL = 'push_sw.js';
  var SW_SCOPE = 'push-sw/';

  function supported() {
    return typeof window !== 'undefined' &&
      window.isSecureContext === true &&
      'serviceWorker' in navigator &&
      'PushManager' in window &&
      'Notification' in window;
  }

  function registration() {
    return navigator.serviceWorker.getRegistration(SW_SCOPE);
  }

  function existing() {
    return registration().then(function (reg) {
      return reg ? reg.pushManager.getSubscription() : null;
    });
  }

  function keyBytes(b64) {
    var s = b64.replace(/-/g, '+').replace(/_/g, '/');
    while (s.length % 4) s += '=';
    var raw = atob(s);
    var out = new Uint8Array(raw.length);
    for (var i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i);
    return out;
  }

  window.agentTalePush = {
    // 'unsupported' | 'default' | 'granted' | 'denied'
    state: function () {
      if (!supported()) return 'unsupported';
      return Notification.permission;
    },

    // This browser's current subscription endpoint, or ''.
    endpoint: function () {
      if (!supported()) return Promise.resolve('');
      return existing().then(function (sub) {
        return sub ? sub.endpoint : '';
      }).catch(function () { return ''; });
    },

    // Ask permission (from a click), register the worker, subscribe with the
    // server's VAPID key. Resolves to PushSubscription.toJSON() as a string;
    // rejects with 'unsupported' | 'denied' | an error message.
    subscribe: function (vapidKey) {
      if (!supported()) return Promise.reject(new Error('unsupported'));
      return Notification.requestPermission().then(function (perm) {
        if (perm !== 'granted') throw new Error('denied');
        return navigator.serviceWorker.register(SW_URL, { scope: SW_SCOPE });
      }).then(function (reg) {
        // Wait until this registration has an active worker.
        if (reg.active) return reg;
        return new Promise(function (resolve) {
          var w = reg.installing || reg.waiting;
          if (!w) return resolve(reg);
          w.addEventListener('statechange', function () {
            if (w.state === 'activated') resolve(reg);
          });
        });
      }).then(function (reg) {
        return reg.pushManager.getSubscription().then(function (sub) {
          if (sub) {
            // A subscription made with another server key cannot be reused.
            var opts = sub.options && sub.options.applicationServerKey;
            var want = keyBytes(vapidKey);
            var same = opts && opts.byteLength === want.byteLength &&
              new Uint8Array(opts).every(function (b, i) { return b === want[i]; });
            if (same) return sub;
            return sub.unsubscribe().then(function () { return null; });
          }
          return null;
        }).then(function (sub) {
          return sub || reg.pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: keyBytes(vapidKey),
          });
        });
      }).then(function (sub) {
        return JSON.stringify(sub.toJSON());
      });
    },

    // Unsubscribe this browser. Resolves to the endpoint that was removed,
    // or '' when there was none.
    unsubscribe: function () {
      if (!supported()) return Promise.resolve('');
      return existing().then(function (sub) {
        if (!sub) return '';
        var ep = sub.endpoint;
        return sub.unsubscribe().then(function () { return ep; });
      });
    },

    // Take the shown notifications of inbox rows from..to off the computer
    // (the server tags them "notification-<id>").
    close: function (from, to) {
      if (!supported()) return Promise.resolve(null);
      return registration().then(function (reg) {
        return reg ? reg.getNotifications() : [];
      }).then(function (list) {
        list.forEach(function (n) {
          var m = /^notification-(\d+)$/.exec(n.tag);
          if (m && Number(m[1]) >= from && Number(m[1]) <= to) n.close();
        });
        return null;
      });
    },
  };
})();
