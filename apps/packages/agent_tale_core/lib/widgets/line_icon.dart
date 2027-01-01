// The app's single icon language — 24x24 viewBox, stroke-only, strokeWidth
// 1.7, round caps/joins. Material icon glyphs are not used anywhere in the UI
// (CI ratchet `raw-material-icon`); add a glyph here instead.
//
// The first block is a pixel-accurate port of the design reference's
// `icon(name,size)` set (Reflexes.dc.html / Agent Tale.dc.html). The second
// block is taken from Lucide (https://lucide.dev, lucide-static 1.62.0, ISC
// License, Copyright (c) Lucide Contributors 2022; portions Copyright (c)
// Cole Bemis 2013-2022 as part of Feather, MIT), which uses the same grid
// and stroke style. To add one, copy the primitives of the Lucide SVG.

import 'package:agent_tale_core/tokens/colors.dart';
import 'package:flutter/material.dart';
import 'package:path_drawing/path_drawing.dart';

enum LineIconGlyph {
  reflex,
  discover,
  store,
  shield,
  create,
  guilds,
  master,
  missions,
  legend,
  settings,
  wallet,
  search,
  bell,
  sun,
  moon,
  bolt,
  burst,
  close,
  check,
  arrowL,
  plus,
  play,
  save,
  clock,
  alert,
  caret,
  eye,
  brain,
  plug,
  link,
  db,
  refresh,
  code,
  star,
  chat,
  library,
  marketplace,
  more,

  /// Google sign-in mark, drawn as a stroke "G" in the same line style.
  google,

  // ── Lucide ──
  alertCircle,
  checkCircle,
  split,
  network,
  pencil,
  trash,
  workflow,
  key,
  lockOpen,
  bot,
  copy,
  layers,
  caretUp,
  chevronRight,
  sliders,
  terminal,
  shop,
  globe,
  user,
  userCheck,
  lock,
  download,
  arrowUp,
  arrowDown,
  arrowRight,
  wifiOff,
  eyeOff,
  verified,
  swap,
  sort,
  filter,
  minus,
  externalLink,
  book,
  mailCheck,
  logOut,
  unlink,
  history,
  help,
  grid,
  gridOff,
  shieldX,
  shieldAlert,
  fitScreen,
  focus,
  puzzle,
  cloudUpload,
  cloud,
  cloudOff,
  cloudCheck,
  xCircle,
  sparkles,
  award,
  upload,
  fileUp,
  undo,
  redo,
  languages,
  text,
  syncOff,
  ruler,
  stopCircle,
  gauge,
  send,
  rocket,
  restart,
  receipt,
  powerOff,
  playCircle,
  hand,
  textSearch,
  info,
  hourglass,
  messages,
  file,
  braces,
  circle,
  calculator,
  wrench,
  imageOff,
  ban,
  sidebarLeft,
  folder,
  pin,
  pinOff,
  chevronDown,
  panelLeftClose,
  panelRightClose,

  // ── Finter Tail artboards (the design's own 24px stroke paths, verbatim) ──
  sunBright,
  person,
  sparkleStar,
  receiptLines,
  monitor,
  slidersVertical,
  gear,
  chevronsUpDown,
  posTerminal,
  tablet,
  plugOff,
  shieldFull,
  triangleAlert,
  checkMark,
  cup,
  tag,
  creditCard,
  diamond,
  searchWide,
  arrowForward,
}

sealed class _Prim {
  const _Prim();
}

class _Path extends _Prim {
  final String d;
  const _Path(this.d);
}

class _Line extends _Prim {
  final double x1, y1, x2, y2;
  const _Line(this.x1, this.y1, this.x2, this.y2);
}

class _Circle extends _Prim {
  final double cx, cy, r;
  const _Circle(this.cx, this.cy, this.r);
}

class _Rect extends _Prim {
  final double x, y, w, h, rx;
  const _Rect(this.x, this.y, this.w, this.h, this.rx);
}

class _Ellipse extends _Prim {
  final double cx, cy, rx, ry;
  const _Ellipse(this.cx, this.cy, this.rx, this.ry);
}

class _Polyline extends _Prim {
  final String points;
  final bool closed;
  const _Polyline(this.points, {this.closed = false});
}

const _p = _Path.new;
const _l = _Line.new;
const _c = _Circle.new;
_Rect _r2(double x, double y, double w, double h, double rx) =>
    _Rect(x, y, w, h, rx);
_Polyline _pl(String p) => _Polyline(p);
_Polyline _pg(String p) => _Polyline(p, closed: true);
_Ellipse _e(double cx, double cy, double rx, double ry) =>
    _Ellipse(cx, cy, rx, ry);

final Map<LineIconGlyph, List<_Prim>> _kGlyphs = {
  LineIconGlyph.reflex: [
    _p('M3 16c4 0 4-9 9-9s5 9 9 9'),
    _c(3, 16, 1.7),
    _c(21, 16, 1.7),
    _c(12, 7, 1.9),
  ],
  LineIconGlyph.discover: [
    _r2(3, 3, 7, 7, 1.2),
    _r2(14, 3, 7, 7, 1.2),
    _r2(3, 14, 7, 7, 1.2),
    _r2(14, 14, 7, 7, 1.2),
  ],
  LineIconGlyph.store: [
    _r2(3, 3, 7, 7, 1.2),
    _r2(14, 3, 7, 7, 1.2),
    _r2(3, 14, 7, 7, 1.2),
    _r2(14, 14, 7, 7, 1.2),
  ],
  LineIconGlyph.shield: [
    _p('M12 3l7 3v5c0 4.8-3.4 7.8-7 9-3.6-1.2-7-4.2-7-9V6z'),
  ],
  LineIconGlyph.create: [
    _c(12, 12, 9),
    _l(12, 8, 12, 16),
    _l(8, 12, 16, 12),
  ],
  LineIconGlyph.guilds: [
    _c(8, 8, 3),
    _c(16.5, 9, 2.4),
    _p('M2.5 20c0-3 2.4-5 5.5-5s5.5 2 5.5 5'),
    _p('M14.5 20c.3-2.6 2-4.2 4-4.2 1.7 0 3 1 3.5 2.5'),
  ],
  LineIconGlyph.master: [
    _l(4.5, 19.5, 14, 10),
    _p('M16.5 3l.95 2.2L19.7 6l-2.25.8L16.5 9l-.95-2.2L13.3 6l2.25-.8z'),
    _c(20, 12, 0.6),
  ],
  LineIconGlyph.missions: [
    _l(6, 21, 6, 4),
    _p('M6 4.5h11l-2.4 3.2L17 11H6'),
  ],
  LineIconGlyph.legend: [
    _r2(2.5, 4, 6, 4.5, 1),
    _r2(15.5, 4, 6, 4.5, 1),
    _r2(9, 15.5, 6, 4.5, 1),
    _p('M5.5 8.5 V12 a2 2 0 0 0 2 2 H11'),
    _p('M18.5 8.5 V12 a2 2 0 0 1-2 2 H13'),
    _l(12, 14, 12, 15.5),
  ],
  LineIconGlyph.settings: [
    _c(12, 12, 3),
    _p('M12 2.5v3M12 18.5v3M3.5 8l2.6 1.5M17.9 14.5l2.6 1.5M3.5 16l2.6-1.5M17.9 9.5l2.6-1.5'),
  ],
  LineIconGlyph.wallet: [
    _r2(3, 6, 18, 13, 2.5),
    _p('M3 10.5h18'),
    _c(17, 14.5, 1.3),
  ],
  LineIconGlyph.search: [
    _c(11, 11, 7),
    _l(16.4, 16.4, 21, 21),
  ],
  LineIconGlyph.bell: [
    _p('M6 9a6 6 0 0 1 12 0c0 4.5 1.6 5.6 2 6H4c.4-.4 2-1.5 2-6z'),
    _p('M9.8 20a2.3 2.3 0 0 0 4.4 0'),
  ],
  LineIconGlyph.sun: [
    _c(12, 12, 4),
    _p('M12 2.5v2.2M12 19.3v2.2M2.5 12h2.2M19.3 12h2.2M5.3 5.3l1.6 1.6M17.1 17.1l1.6 1.6M18.7 5.3l-1.6 1.6M6.9 17.1l-1.6 1.6'),
  ],
  LineIconGlyph.moon: [
    _p('M20 13.5A8 8 0 1 1 10.5 4a6.2 6.2 0 0 0 9.5 9.5z'),
  ],
  LineIconGlyph.bolt: [
    _pg('13,2 4,13.5 11,13.5 10,22 20,9.5 13,9.5'),
  ],
  LineIconGlyph.burst: [
    _pg('13,2 4,13.5 11,13.5 10,22 20,9.5 13,9.5'),
    _l(2.5, 5, 4.5, 7),
    _l(21.5, 17, 19.5, 15),
    _l(3.5, 18, 5.5, 16.5),
  ],
  LineIconGlyph.close: [
    _l(6, 6, 18, 18),
    _l(18, 6, 6, 18),
  ],
  LineIconGlyph.check: [
    _pl('4.5,12.5 9.5,17.5 19.5,6.5'),
  ],
  LineIconGlyph.arrowL: [
    _pl('14.5,5.5 8,12 14.5,18.5'),
  ],
  LineIconGlyph.plus: [
    _l(12, 5, 12, 19),
    _l(5, 12, 19, 12),
  ],
  LineIconGlyph.play: [
    _pg('8,5 19,12 8,19'),
  ],
  LineIconGlyph.save: [
    _p('M5 4h11l3 3v13a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1z'),
    _p('M8 4v5h7V4'),
    _r2(8, 13, 8, 6, 1),
  ],
  LineIconGlyph.clock: [
    _c(12, 12, 8.2),
    _pl('12,7.5 12,12 15.2,14'),
  ],
  LineIconGlyph.alert: [
    _p('M12 3.5l8.5 15H3.5z'),
    _l(12, 9.5, 12, 13.5),
    _c(12, 16.4, 0.55),
  ],
  LineIconGlyph.caret: [
    _pl('6,9 12,15 18,9'),
  ],
  LineIconGlyph.eye: [
    _p('M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7-10-7-10-7z'),
    _c(12, 12, 3),
  ],
  LineIconGlyph.brain: [
    _p('M9.2 4.5A2.8 2.8 0 0 0 6.5 7 2.6 2.6 0 0 0 4.6 12 2.6 2.6 0 0 0 6.5 17a2.8 2.8 0 0 0 2.7 2.5'),
    _p('M14.8 4.5A2.8 2.8 0 0 1 17.5 7 2.6 2.6 0 0 1 19.4 12 2.6 2.6 0 0 1 17.5 17a2.8 2.8 0 0 1-2.7 2.5'),
    _l(12, 4.5, 12, 19.5),
    _p('M12 8.5h-2M12 12h2M12 15.5h-2'),
  ],
  LineIconGlyph.plug: [
    _l(9, 3, 9, 8),
    _l(15, 3, 15, 8),
    _p('M7 8h10v2.5a5 5 0 0 1-10 0z'),
    _l(12, 15.5, 12, 21),
  ],
  LineIconGlyph.link: [
    _p('M9.5 14.5l5-5'),
    _p('M11 8l1.2-1.2a3.5 3.5 0 0 1 5 5L17 13'),
    _p('M13 16l-1.2 1.2a3.5 3.5 0 0 1-5-5L7 11'),
  ],
  LineIconGlyph.db: [
    _e(12, 6, 7, 2.6),
    _p('M5 6v12c0 1.4 3.1 2.6 7 2.6s7-1.2 7-2.6V6'),
    _p('M5 12c0 1.4 3.1 2.6 7 2.6s7-1.2 7-2.6'),
  ],
  LineIconGlyph.refresh: [
    _p('M20 11.5A8 8 0 0 0 6 7l-1.5 1.5'),
    _p('M4 12.5A8 8 0 0 0 18 17l1.5-1.5'),
    _pl('4.5,4 4.5,8.5 9,8.5'),
    _pl('19.5,20 19.5,15.5 15,15.5'),
  ],
  // Archetype icons (ARCH map in Agent Tale.dc.html): wizard→code,
  // oracle→star, bard→chat, scholar→library, merchant→marketplace.
  LineIconGlyph.code: [
    _pl('8,8 4,12 8,16'),
    _pl('16,8 20,12 16,16'),
    _l(13.5, 6, 10.5, 18),
  ],
  LineIconGlyph.star: [
    _pg('12,3 14.6,9 21,9.4 16,13.7 17.7,20 12,16.4 6.3,20 8,13.7 3,9.4 9.4,9'),
  ],
  LineIconGlyph.chat: [
    _p('M4 5h16a1 1 0 0 1 1 1v9a1 1 0 0 1-1 1H9l-4 4v-4H4a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z'),
  ],
  LineIconGlyph.library: [
    _p('M5 4h13a1 1 0 0 1 1 1v16l-7.5-4L4 21V5a1 1 0 0 1 1-1z'),
  ],
  LineIconGlyph.marketplace: [
    _p('M5.5 8h13l-1.1 11.2a1 1 0 0 1-1 .8H7.6a1 1 0 0 1-1-.8z'),
    _p('M9 8a3 3 0 0 1 6 0'),
  ],
  // Design `more:[C(6,12,1.5),C(12,12,1.5),C(18,12,1.5)]` — mobile bottom
  // nav "More" ellipsis.
  LineIconGlyph.more: [
    _c(6, 12, 1.5),
    _c(12, 12, 1.5),
    _c(18, 12, 1.5),
  ],
  LineIconGlyph.google: [
    _p('M20 12a8 8 0 1 1-2.34-5.66'),
    _p('M20 12h-7.5'),
  ],
  LineIconGlyph.alertCircle: [
    _c(12, 12, 10),
    _l(12, 8, 12, 12),
    _l(12, 16, 12.01, 16),
  ],
  LineIconGlyph.checkCircle: [
    _c(12, 12, 10),
    _p('m16 9-5.5 5.5L8 12'),
  ],
  LineIconGlyph.split: [
    _p('M16 3h5v5'),
    _p('M8 3H3v5'),
    _p('M12 22v-8.3a4 4 0 0 0-1.172-2.872L3 3'),
    _p('m15 9 6-6'),
  ],
  LineIconGlyph.network: [
    _r2(16, 16, 6, 6, 1),
    _r2(2, 16, 6, 6, 1),
    _r2(9, 2, 6, 6, 1),
    _p('M5 16v-3a1 1 0 0 1 1-1h12a1 1 0 0 1 1 1v3'),
    _p('M12 12V8'),
  ],
  LineIconGlyph.pencil: [
    _p('M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z'),
    _p('m15 5 4 4'),
  ],
  LineIconGlyph.trash: [
    _p('M10 11v6'),
    _p('M14 11v6'),
    _p('M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6'),
    _p('M3 6h18'),
    _p('M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2'),
  ],
  LineIconGlyph.workflow: [
    _r2(3, 3, 8, 8, 2),
    _p('M7 11v4a2 2 0 0 0 2 2h4'),
    _r2(13, 13, 8, 8, 2),
  ],
  LineIconGlyph.key: [
    _p('M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z'),
    _c(16.5, 7.5, 0.5),
  ],
  LineIconGlyph.lockOpen: [
    _r2(3, 11, 18, 11, 2),
    _p('M7 11V7a5 5 0 0 1 9.9-1'),
  ],
  LineIconGlyph.bot: [
    _p('M12 8V4H8'),
    _r2(4, 8, 16, 12, 2),
    _p('M2 14h2'),
    _p('M20 14h2'),
    _p('M15 13v2'),
    _p('M9 13v2'),
  ],
  LineIconGlyph.copy: [
    _r2(8, 8, 14, 14, 2),
    _p('M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2'),
  ],
  LineIconGlyph.layers: [
    _p('M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83z'),
    _p('M2 12a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 12'),
    _p('M2 17a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 17'),
  ],
  LineIconGlyph.caretUp: [
    _p('m18 15-6-6-6 6'),
  ],
  LineIconGlyph.chevronRight: [
    _p('m9 18 6-6-6-6'),
  ],
  LineIconGlyph.sliders: [
    _p('M10 5H3'),
    _p('M12 19H3'),
    _p('M14 3v4'),
    _p('M16 17v4'),
    _p('M21 12h-9'),
    _p('M21 19h-5'),
    _p('M21 5h-7'),
    _p('M8 10v4'),
    _p('M8 12H3'),
  ],
  LineIconGlyph.terminal: [
    _p('M12 19h8'),
    _p('m4 17 6-6-6-6'),
  ],
  LineIconGlyph.shop: [
    _p('M15 21v-5a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v5'),
    _p('M17.774 10.31a1.12 1.12 0 0 0-1.549 0 2.5 2.5 0 0 1-3.451 0 1.12 1.12 0 0 0-1.548 0 2.5 2.5 0 0 1-3.452 0 1.12 1.12 0 0 0-1.549 0 2.5 2.5 0 0 1-3.77-3.248l2.889-4.184A2 2 0 0 1 7 2h10a2 2 0 0 1 1.653.873l2.895 4.192a2.5 2.5 0 0 1-3.774 3.244'),
    _p('M4 10.95V19a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8.05'),
  ],
  LineIconGlyph.globe: [
    _c(12, 12, 10),
    _p('M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20'),
    _p('M2 12h20'),
  ],
  LineIconGlyph.userCheck: [
    _p('m16 11 2 2 4-4'),
    _p('M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2'),
    _c(9, 7, 4),
  ],
  LineIconGlyph.user: [
    _p('M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2'),
    _c(12, 7, 4),
  ],
  LineIconGlyph.lock: [
    _r2(3, 11, 18, 11, 2),
    _p('M7 11V7a5 5 0 0 1 10 0v4'),
  ],
  LineIconGlyph.download: [
    _p('M12 15V3'),
    _p('M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4'),
    _p('m7 10 5 5 5-5'),
  ],
  LineIconGlyph.arrowUp: [
    _p('m5 12 7-7 7 7'),
    _p('M12 19V5'),
  ],
  LineIconGlyph.arrowDown: [
    _p('M12 5v14'),
    _p('m19 12-7 7-7-7'),
  ],
  LineIconGlyph.arrowRight: [
    _p('M5 12h14'),
    _p('m12 5 7 7-7 7'),
  ],
  LineIconGlyph.wifiOff: [
    _p('M12 20h.01'),
    _p('M8.5 16.429a5 5 0 0 1 7 0'),
    _p('M5 12.859a10 10 0 0 1 5.17-2.69'),
    _p('M19 12.859a10 10 0 0 0-2.007-1.523'),
    _p('M2 8.82a15 15 0 0 1 4.177-2.643'),
    _p('M22 8.82a15 15 0 0 0-11.288-3.764'),
    _p('m2 2 20 20'),
  ],
  LineIconGlyph.eyeOff: [
    _p('M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49'),
    _p('M14.084 14.158a3 3 0 0 1-4.242-4.242'),
    _p('M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143'),
    _p('m2 2 20 20'),
  ],
  LineIconGlyph.verified: [
    _p('M3.85 8.62a4 4 0 0 1 4.78-4.77 4 4 0 0 1 6.74 0 4 4 0 0 1 4.78 4.78 4 4 0 0 1 0 6.74 4 4 0 0 1-4.77 4.78 4 4 0 0 1-6.75 0 4 4 0 0 1-4.78-4.77 4 4 0 0 1 0-6.76Z'),
    _p('m16 9-5.5 5.5L8 12'),
  ],
  LineIconGlyph.swap: [
    _p('M8 3 4 7l4 4'),
    _p('M4 7h16'),
    _p('m16 21 4-4-4-4'),
    _p('M20 17H4'),
  ],
  LineIconGlyph.sort: [
    _p('M2 5h20'),
    _p('M6 12h12'),
    _p('M9 19h6'),
  ],
  LineIconGlyph.filter: [
    _p('M10 20a1 1 0 0 0 .553.895l2 1A1 1 0 0 0 14 21v-7a2 2 0 0 1 .517-1.341L21.74 4.67A1 1 0 0 0 21 3H3a1 1 0 0 0-.742 1.67l7.225 7.989A2 2 0 0 1 10 14z'),
  ],
  LineIconGlyph.minus: [
    _p('M5 12h14'),
  ],
  LineIconGlyph.externalLink: [
    _p('M15 3h6v6'),
    _p('M10 14 21 3'),
    _p('M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6'),
  ],
  LineIconGlyph.book: [
    _p('M12 5v16'),
    _p('M20.001 19A2 2 0 0022 17V5a2 2 0 00-1.999-2L16 3.002A5 5 0 0012 5a5 5 0 00-4-2H4a2 2 0 00-2 2v12a2 2 0 001.999 2H8a5 5 0 014 2 5 5 0 014-2z'),
  ],
  LineIconGlyph.mailCheck: [
    _p('M22 13V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v12c0 1.1.9 2 2 2h8'),
    _p('m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7'),
    _p('m16 19 2 2 4-4'),
  ],
  LineIconGlyph.logOut: [
    _p('m16 17 5-5-5-5'),
    _p('M21 12H9'),
    _p('M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4'),
  ],
  LineIconGlyph.unlink: [
    _p('m18.84 12.25 1.72-1.71h-.02a5.004 5.004 0 0 0-.12-7.07 5.006 5.006 0 0 0-6.95 0l-1.72 1.71'),
    _p('m5.17 11.75-1.71 1.71a5.004 5.004 0 0 0 .12 7.07 5.006 5.006 0 0 0 6.95 0l1.71-1.71'),
    _l(8, 2, 8, 5),
    _l(2, 8, 5, 8),
    _l(16, 19, 16, 22),
    _l(19, 16, 22, 16),
  ],
  LineIconGlyph.history: [
    _p('M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8'),
    _p('M3 3v5h5'),
    _p('M12 7v5l4 2'),
  ],
  LineIconGlyph.help: [
    _c(12, 12, 10),
    _p('M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3'),
    _p('M12 17h.01'),
  ],
  LineIconGlyph.grid: [
    _r2(3, 3, 18, 18, 2),
    _p('M3 9h18'),
    _p('M3 15h18'),
    _p('M9 3v18'),
    _p('M15 3v18'),
  ],
  LineIconGlyph.gridOff: [
    _p('M12 3v17a1 1 0 0 1-1 1H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v6a1 1 0 0 1-1 1H3'),
    _p('m16.5 16.5 5 5'),
    _p('m16.5 21.5 5-5'),
  ],
  LineIconGlyph.shieldX: [
    _p('M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z'),
    _p('m14.5 9.5-5 5'),
    _p('m9.5 9.5 5 5'),
  ],
  LineIconGlyph.shieldAlert: [
    _p('M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z'),
    _p('M12 8v4'),
    _p('M12 16h.01'),
  ],
  LineIconGlyph.fitScreen: [
    _p('M8 3H5a2 2 0 0 0-2 2v3'),
    _p('M21 8V5a2 2 0 0 0-2-2h-3'),
    _p('M3 16v3a2 2 0 0 0 2 2h3'),
    _p('M16 21h3a2 2 0 0 0 2-2v-3'),
  ],
  LineIconGlyph.focus: [
    _c(12, 12, 3),
    _p('M3 7V5a2 2 0 0 1 2-2h2'),
    _p('M17 3h2a2 2 0 0 1 2 2v2'),
    _p('M21 17v2a2 2 0 0 1-2 2h-2'),
    _p('M7 21H5a2 2 0 0 1-2-2v-2'),
  ],
  LineIconGlyph.puzzle: [
    _p('M15.39 4.39a1 1 0 0 0 1.68-.474 2.5 2.5 0 1 1 3.014 3.015 1 1 0 0 0-.474 1.68l1.683 1.682a2.414 2.414 0 0 1 0 3.414L19.61 15.39a1 1 0 0 1-1.68-.474 2.5 2.5 0 1 0-3.014 3.015 1 1 0 0 1 .474 1.68l-1.683 1.682a2.414 2.414 0 0 1-3.414 0L8.61 19.61a1 1 0 0 0-1.68.474 2.5 2.5 0 1 1-3.014-3.015 1 1 0 0 0 .474-1.68l-1.683-1.682a2.414 2.414 0 0 1 0-3.414L4.39 8.61a1 1 0 0 1 1.68.474 2.5 2.5 0 1 0 3.014-3.015 1 1 0 0 1-.474-1.68l1.683-1.682a2.414 2.414 0 0 1 3.414 0z'),
  ],
  LineIconGlyph.cloudUpload: [
    _p('M12 13v8'),
    _p('M4 14.899A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.5 8.242'),
    _p('m8 17 4-4 4 4'),
  ],
  LineIconGlyph.cloud: [
    _p('M17.5 19H9a7 7 0 1 1 6.71-9h1.79a4.5 4.5 0 1 1 0 9Z'),
  ],
  LineIconGlyph.cloudOff: [
    _p('M10.94 5.274A7 7 0 0 1 15.71 10h1.79a4.5 4.5 0 0 1 4.222 6.057'),
    _p('M18.796 18.81A4.5 4.5 0 0 1 17.5 19H9A7 7 0 0 1 5.79 5.78'),
    _p('m2 2 20 20'),
  ],
  LineIconGlyph.cloudCheck: [
    _p('m17 15-5.5 5.5L9 18'),
    _p('M5.516 16.07A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 3.501 7.327'),
  ],
  LineIconGlyph.xCircle: [
    _c(12, 12, 10),
    _p('m15 9-6 6'),
    _p('m9 9 6 6'),
  ],
  LineIconGlyph.sparkles: [
    _p('M11.017 2.814a1 1 0 0 1 1.966 0l1.051 5.558a2 2 0 0 0 1.594 1.594l5.558 1.051a1 1 0 0 1 0 1.966l-5.558 1.051a2 2 0 0 0-1.594 1.594l-1.051 5.558a1 1 0 0 1-1.966 0l-1.051-5.558a2 2 0 0 0-1.594-1.594l-5.558-1.051a1 1 0 0 1 0-1.966l5.558-1.051a2 2 0 0 0 1.594-1.594z'),
    _p('M20 2v4'),
    _p('M22 4h-4'),
    _c(4, 20, 2),
  ],
  LineIconGlyph.award: [
    _p('m15.477 12.89 1.515 8.526a.5.5 0 0 1-.81.47l-3.58-2.687a1 1 0 0 0-1.197 0l-3.586 2.686a.5.5 0 0 1-.81-.469l1.514-8.526'),
    _c(12, 8, 6),
  ],
  LineIconGlyph.upload: [
    _p('M12 3v12'),
    _p('m17 8-5-5-5 5'),
    _p('M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4'),
  ],
  LineIconGlyph.fileUp: [
    _p('M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z'),
    _p('M14 2v5a1 1 0 0 0 1 1h5'),
    _p('M12 12v6'),
    _p('m15 15-3-3-3 3'),
  ],
  LineIconGlyph.undo: [
    _p('M9 14 4 9l5-5'),
    _p('M4 9h10.5a5.5 5.5 0 0 1 5.5 5.5a5.5 5.5 0 0 1-5.5 5.5H11'),
  ],
  LineIconGlyph.redo: [
    _p('m15 14 5-5-5-5'),
    _p('M20 9H9.5A5.5 5.5 0 0 0 4 14.5A5.5 5.5 0 0 0 9.5 20H13'),
  ],
  LineIconGlyph.languages: [
    _p('m5 8 6 6'),
    _p('m4 14 6-6 2-3'),
    _p('M2 5h12'),
    _p('M7 2h1'),
    _p('m22 22-5-10-5 10'),
    _p('M14 18h6'),
  ],
  LineIconGlyph.text: [
    _p('M12 4v16'),
    _p('M4 7V5a1 1 0 0 1 1-1h14a1 1 0 0 1 1 1v2'),
    _p('M9 20h6'),
  ],
  LineIconGlyph.syncOff: [
    _p('M21 8L18.74 5.74A9.75 9.75 0 0 0 12 3C11 3 10.03 3.16 9.13 3.47'),
    _p('M8 16H3v5'),
    _p('M3 12C3 9.51 4 7.26 5.64 5.64'),
    _p('m3 16 2.26 2.26A9.75 9.75 0 0 0 12 21c2.49 0 4.74-1 6.36-2.64'),
    _p('M21 12c0 1-.16 1.97-.47 2.87'),
    _p('M21 3v5h-5'),
    _p('M22 22 2 2'),
  ],
  LineIconGlyph.ruler: [
    _p('M21.3 15.3a2.4 2.4 0 0 1 0 3.4l-2.6 2.6a2.4 2.4 0 0 1-3.4 0L2.7 8.7a2.41 2.41 0 0 1 0-3.4l2.6-2.6a2.41 2.41 0 0 1 3.4 0Z'),
    _p('m14.5 12.5 2-2'),
    _p('m11.5 9.5 2-2'),
    _p('m8.5 6.5 2-2'),
    _p('m17.5 15.5 2-2'),
  ],
  LineIconGlyph.stopCircle: [
    _c(12, 12, 10),
    _r2(9, 9, 6, 6, 1),
  ],
  LineIconGlyph.gauge: [
    _p('m12 14 4-4'),
    _p('M3.34 19a10 10 0 1 1 17.32 0'),
  ],
  LineIconGlyph.send: [
    _p('M14.536 21.686a.5.5 0 0 0 .937-.024l6.5-19a.496.496 0 0 0-.635-.635l-19 6.5a.5.5 0 0 0-.024.937l7.93 3.18a2 2 0 0 1 1.112 1.11z'),
    _p('m21.854 2.147-10.94 10.939'),
  ],
  LineIconGlyph.rocket: [
    _p('M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5'),
    _p('M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09'),
    _p('M9 12a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.4 22.4 0 0 1-4 2z'),
    _p('M9 12H4s.55-3.03 2-4c1.62-1.08 5 .05 5 .05'),
  ],
  LineIconGlyph.restart: [
    _p('M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8'),
    _p('M3 3v5h5'),
  ],
  LineIconGlyph.receipt: [
    _p('M12 17V7'),
    _p('M16 8h-6a2 2 0 0 0 0 4h4a2 2 0 0 1 0 4H8'),
    _p('M4 3a1 1 0 0 1 1-1 1.3 1.3 0 0 1 .7.2l.933.6a1.3 1.3 0 0 0 1.4 0l.934-.6a1.3 1.3 0 0 1 1.4 0l.933.6a1.3 1.3 0 0 0 1.4 0l.933-.6a1.3 1.3 0 0 1 1.4 0l.934.6a1.3 1.3 0 0 0 1.4 0l.933-.6A1.3 1.3 0 0 1 19 2a1 1 0 0 1 1 1v18a1 1 0 0 1-1 1 1.3 1.3 0 0 1-.7-.2l-.933-.6a1.3 1.3 0 0 0-1.4 0l-.934.6a1.3 1.3 0 0 1-1.4 0l-.933-.6a1.3 1.3 0 0 0-1.4 0l-.933.6a1.3 1.3 0 0 1-1.4 0l-.934-.6a1.3 1.3 0 0 0-1.4 0l-.933.6a1.3 1.3 0 0 1-.7.2 1 1 0 0 1-1-1z'),
  ],
  LineIconGlyph.powerOff: [
    _p('M18.36 6.64A9 9 0 0 1 20.77 15'),
    _p('M6.16 6.16a9 9 0 1 0 12.68 12.68'),
    _p('M12 2v4'),
    _p('m2 2 20 20'),
  ],
  LineIconGlyph.playCircle: [
    _p('M9 9.003a1 1 0 0 1 1.517-.859l4.997 2.997a1 1 0 0 1 0 1.718l-4.997 2.997A1 1 0 0 1 9 14.996z'),
    _c(12, 12, 10),
  ],
  LineIconGlyph.hand: [
    _p('M18 11V6a2 2 0 0 0-2-2a2 2 0 0 0-2 2'),
    _p('M14 10V4a2 2 0 0 0-2-2a2 2 0 0 0-2 2v2'),
    _p('M10 10.5V6a2 2 0 0 0-2-2a2 2 0 0 0-2 2v8'),
    _p('M18 8a2 2 0 1 1 4 0v6a8 8 0 0 1-8 8h-2c-2.8 0-4.5-.86-5.99-2.34l-3.6-3.6a2 2 0 0 1 2.83-2.82L7 15'),
  ],
  LineIconGlyph.textSearch: [
    _p('M21 5H3'),
    _p('M10 12H3'),
    _p('M10 19H3'),
    _c(17, 15, 3),
    _p('m21 19-1.9-1.9'),
  ],
  LineIconGlyph.info: [
    _c(12, 12, 10),
    _p('M12 16v-4'),
    _p('M12 8h.01'),
  ],
  LineIconGlyph.hourglass: [
    _p('M5 22h14'),
    _p('M5 2h14'),
    _p('M17 22v-4.172a2 2 0 0 0-.586-1.414L12 12l-4.414 4.414A2 2 0 0 0 7 17.828V22'),
    _p('M7 2v4.172a2 2 0 0 0 .586 1.414L12 12l4.414-4.414A2 2 0 0 0 17 6.172V2'),
  ],
  LineIconGlyph.messages: [
    _p('M16 10a2 2 0 0 1-2 2H6.828a2 2 0 0 0-1.414.586l-2.202 2.202A.71.71 0 0 1 2 14.286V4a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z'),
    _p('M20 9a2 2 0 0 1 2 2v10.286a.71.71 0 0 1-1.212.502l-2.202-2.202A2 2 0 0 0 17.172 19H10a2 2 0 0 1-2-2v-1'),
  ],
  LineIconGlyph.file: [
    _p('M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z'),
    _p('M14 2v5a1 1 0 0 0 1 1h5'),
    _p('M10 9H8'),
    _p('M16 13H8'),
    _p('M16 17H8'),
  ],
  LineIconGlyph.braces: [
    _p('M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5c0 1.1.9 2 2 2h1'),
    _p('M16 21h1a2 2 0 0 0 2-2v-5c0-1.1.9-2 2-2a2 2 0 0 1-2-2V5a2 2 0 0 0-2-2h-1'),
  ],
  LineIconGlyph.circle: [
    _c(12, 12, 10),
  ],
  LineIconGlyph.calculator: [
    _r2(4, 2, 16, 20, 2),
    _l(8, 6, 16, 6),
    _l(16, 14, 16, 18),
    _p('M16 10h.01'),
    _p('M12 10h.01'),
    _p('M8 10h.01'),
    _p('M12 14h.01'),
    _p('M8 14h.01'),
    _p('M12 18h.01'),
    _p('M8 18h.01'),
  ],
  LineIconGlyph.wrench: [
    _p('M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.106-3.105c.32-.322.863-.22.983.218a6 6 0 0 1-8.259 7.057l-7.91 7.91a1 1 0 0 1-2.999-3l7.91-7.91a6 6 0 0 1 7.057-8.259c.438.12.54.662.219.984z'),
  ],
  LineIconGlyph.imageOff: [
    _l(2, 2, 22, 22),
    _p('M10.41 10.41a2 2 0 1 1-2.83-2.83'),
    _l(13.5, 13.5, 6, 21),
    _l(18, 12, 21, 15),
    _p('M3.59 3.59A1.99 1.99 0 0 0 3 5v14a2 2 0 0 0 2 2h14c.55 0 1.052-.22 1.41-.59'),
    _p('M21 15V5a2 2 0 0 0-2-2H9'),
  ],
  LineIconGlyph.ban: [
    _c(12, 12, 10),
    _p('M4.929 4.929 19.07 19.071'),
  ],
  LineIconGlyph.sidebarLeft: [
    _r2(3, 3, 18, 18, 2),
    _l(9, 3, 9, 21),
  ],
  LineIconGlyph.folder: [
    _p('M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 8 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z'),
  ],
  LineIconGlyph.pin: [
    _l(12, 17, 12, 22),
    _p('M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z'),
  ],
  LineIconGlyph.pinOff: [
    _l(12, 17, 12, 22),
    _l(2, 2, 22, 22),
    _p('M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h11'),
    _p('M15 9.34V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H7.89'),
  ],
  LineIconGlyph.chevronDown: [
    _p('m6 9 6 6 6-6'),
  ],
  // Kenar Notu shell: collapse the sidebar / close the assistant column.
  LineIconGlyph.panelLeftClose: [
    _p('M3 4h18v16H3z'),
    _p('M9 4v16'),
    _p('M16 9l-3 3 3 3'),
  ],
  LineIconGlyph.panelRightClose: [
    _p('M3 4h18v16H3z'),
    _p('M15 4v16'),
    _p('M8 9l3 3-3 3'),
  ],
  // ── Finter Tail artboards ──
  LineIconGlyph.sunBright: [
    _p('M12 17a5 5 0 1 0 0-10 5 5 0 0 0 0 10zM12 1v2M12 21v2M4.2 4.2l1.4 1.4M18.4 18.4l1.4 1.4M1 12h2M21 12h2M4.2 19.8l1.4-1.4M18.4 5.6l1.4-1.4'),
  ],
  LineIconGlyph.person: [
    _p('M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2M12 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z'),
  ],
  LineIconGlyph.sparkleStar: [
    _p('M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9zM19 3v4M17 5h4M5 17v4M3 19h4'),
  ],
  LineIconGlyph.receiptLines: [
    _p('M5 2h14v20l-3-2-2 2-2-2-2 2-2-2-3 2zM9 7h6M9 11h6M9 15h4'),
  ],
  LineIconGlyph.monitor: [
    _p('M3 5h18v12H3zM8 21h8M12 17v4'),
  ],
  LineIconGlyph.slidersVertical: [
    _p('M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6'),
  ],
  LineIconGlyph.gear: [
    _p('M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z'),
    _p('M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z'),
  ],
  LineIconGlyph.chevronsUpDown: [
    _p('M7 15l5 5 5-5M7 9l5-5 5 5'),
  ],
  LineIconGlyph.posTerminal: [
    _p('M6 2h12v20H6zM9 6h6M9 10h6M9 14h2M13 14h2M9 18h2M13 18h2'),
  ],
  LineIconGlyph.tablet: [
    _p('M4 3h16v18H4zM10 18h4'),
  ],
  LineIconGlyph.plugOff: [
    _p('M12 22v-5M9 8V2M15 8V2M18 8v5a6 6 0 0 1-12 0V8zM2 2l20 20'),
  ],
  LineIconGlyph.shieldFull: [
    _p('M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z'),
  ],
  LineIconGlyph.triangleAlert: [
    _p('M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z'),
  ],
  LineIconGlyph.checkMark: [
    _p('M20 6L9 17l-5-5'),
  ],
  LineIconGlyph.cup: [
    _p('M17 8h1a4 4 0 0 1 0 8h-1M3 8h14v9a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4zM6 2v2M10 2v2M14 2v2'),
  ],
  LineIconGlyph.tag: [
    _p('M20.6 13.4l-7.2 7.2a2 2 0 0 1-2.8 0L2 12V2h10l8.6 8.6a2 2 0 0 1 0 2.8zM7 7h.01'),
  ],
  LineIconGlyph.creditCard: [
    _p('M2 6h20v12H2zM2 10h20'),
  ],
  // FKasa draws it on a 100-unit box (stroke 9); scaled to 24.
  LineIconGlyph.diamond: [
    _p('M12 2.4 21.6 12 12 21.6 2.4 12z'),
  ],
  LineIconGlyph.searchWide: [
    _p('M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16zM21 21l-4.3-4.3'),
  ],
  LineIconGlyph.arrowForward: [
    _p('M5 12h14M13 6l6 6-6 6'),
  ],
};

/// Whether [glyph] has drawing data — a glyph added to the enum without an
/// entry in the table would otherwise render as empty space.
@visibleForTesting
bool lineIconHasGlyph(LineIconGlyph glyph) =>
    _kGlyphs[glyph]?.isNotEmpty ?? false;

Path _pointsToPath(String points, bool closed) {
  final path = Path();
  final pairs = points.trim().split(RegExp(r'\s+'));
  for (var i = 0; i < pairs.length; i++) {
    final xy = pairs[i].split(',');
    final x = double.parse(xy[0]);
    final y = double.parse(xy[1]);
    i == 0 ? path.moveTo(x, y) : path.lineTo(x, y);
  }
  if (closed) path.close();
  return path;
}

/// Renders one glyph from the design's custom outline icon set — a
/// stroke-only, round-cap/join 24x24-viewBox vector, matching
/// `function icon(name,size)` in the `.dc.html` reference exactly.
class LineIcon extends StatelessWidget {
  final LineIconGlyph glyph;
  final double size;

  /// Stroke colour; falls back to the ambient [IconTheme] colour, like
  /// [Icon] does.
  final Color? color;
  final double strokeWidth;

  /// Announced by screen readers. Leave null for decorative icons (the
  /// surrounding button or row carries the label).
  final String? semanticLabel;

  const LineIcon(
    this.glyph, {
    super.key,
    this.size = 20,
    this.color,
    this.strokeWidth = 1.7,
    this.semanticLabel,
  });

  @override
  Widget build(BuildContext context) {
    // `CustomPaint.size` is only a preference: under tight constraints (a
    // fixed-size Container/SizedBox parent, a TextField prefix slot) the
    // painter would stretch to fill the box and the glyph scale with it.
    // Centering a fixed square keeps the declared [size] everywhere, like
    // [Icon] does; the 1.0 factors keep it shrink-wrapped in loose layouts.
    final paint = Center(
      widthFactor: 1,
      heightFactor: 1,
      child: SizedBox.square(
        dimension: size,
        child: CustomPaint(
          painter: _LineIconPainter(
            glyph: glyph,
            color: color ?? IconTheme.of(context).color ?? context.colors.textB,
            strokeWidth: strokeWidth,
          ),
        ),
      ),
    );
    if (semanticLabel == null) return ExcludeSemantics(child: paint);
    return Semantics(label: semanticLabel, image: true, child: paint);
  }
}

class _LineIconPainter extends CustomPainter {
  final LineIconGlyph glyph;
  final Color color;
  final double strokeWidth;

  const _LineIconPainter({
    required this.glyph,
    required this.color,
    required this.strokeWidth,
  });

  @override
  void paint(Canvas canvas, Size size) {
    final scale = size.width / 24;
    canvas.save();
    canvas.scale(scale, scale);
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = strokeWidth
      ..strokeCap = StrokeCap.round
      ..strokeJoin = StrokeJoin.round;

    for (final prim in _kGlyphs[glyph] ?? const []) {
      switch (prim) {
        case final _Path p:
          canvas.drawPath(parseSvgPathData(p.d), paint);
        case final _Line l:
          canvas.drawLine(Offset(l.x1, l.y1), Offset(l.x2, l.y2), paint);
        case final _Circle c:
          canvas.drawCircle(Offset(c.cx, c.cy), c.r, paint);
        case final _Rect r:
          canvas.drawRRect(
            RRect.fromRectAndRadius(
              Rect.fromLTWH(r.x, r.y, r.w, r.h),
              Radius.circular(r.rx),
            ),
            paint,
          );
        case final _Ellipse e:
          canvas.drawOval(
            Rect.fromCenter(
              center: Offset(e.cx, e.cy),
              width: e.rx * 2,
              height: e.ry * 2,
            ),
            paint,
          );
        case final _Polyline pl:
          canvas.drawPath(_pointsToPath(pl.points, pl.closed), paint);
      }
    }
    canvas.restore();
  }

  @override
  bool shouldRepaint(_LineIconPainter old) =>
      old.glyph != glyph ||
      old.color != color ||
      old.strokeWidth != strokeWidth;
}
