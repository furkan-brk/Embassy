// Loads a screen's code the first time it is opened.
import 'package:agent_tale_core/tokens/motion/app_transitions.dart';
import 'package:agent_tale_core/tokens/spacing.dart';
import 'package:agent_tale_core/tokens/typography.dart';
import 'package:agent_tale_core/widgets/app_buttons.dart';
import 'package:agent_tale_core/widgets/app_spinner.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// Builds a `deferred as` screen once its library is loaded.
///
/// A library that already loaded builds synchronously — no placeholder frame —
/// so revisiting a deferred route animates exactly like a plain one instead of
/// flashing a spinner first. The first load swaps placeholder → screen through
/// [AppContentSwitcher], the app's shared transition.
class DeferredWidget extends StatefulWidget {
  final Future<void> Function() loader;
  final Widget Function() builder;
  final Widget? placeholder;

  const DeferredWidget({
    super.key,
    required this.loader,
    required this.builder,
    this.placeholder,
  });

  @override
  State<DeferredWidget> createState() => _DeferredWidgetState();
}

class _DeferredWidgetState extends State<DeferredWidget> {
  static final Map<Function, Future<void>> _loadedLibraries = {};

  /// Loaders whose library finished loading — built without a future.
  static final Set<Function> _ready = {};
  Future<void>? _loadFuture;

  Future<void> _load() {
    final loader = widget.loader;
    return _loadedLibraries.putIfAbsent(loader, () {
      return loader()
          .then((_) => _ready.add(loader))
          .catchError((Object error) {
        _loadedLibraries.remove(loader);
        throw error;
      });
    });
  }

  @override
  void initState() {
    super.initState();
    if (!_ready.contains(widget.loader)) _loadFuture = _load();
  }

  @override
  Widget build(BuildContext context) {
    // Already loaded at mount → plain synchronous build, no placeholder frame.
    if (_loadFuture == null) return widget.builder();
    return FutureBuilder<void>(
      future: _loadFuture,
      builder: (context, snapshot) {
        final done = snapshot.connectionState == ConnectionState.done;
        final String phase;
        final Widget child;
        if (done && snapshot.hasError) {
          phase = 'error';
          child = _error(context);
        } else if (done) {
          phase = 'ready';
          child = widget.builder();
        } else {
          phase = 'loading';
          child = widget.placeholder ??
              const Center(child: AppSpinner(size: AppSpinnerSize.lg));
        }
        return AppContentSwitcher(
          expand: true,
          child: KeyedSubtree(key: ValueKey(phase), child: child),
        );
      },
    );
  }

  Widget _error(BuildContext context) {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          const LineIcon(LineIconGlyph.cloudOff, size: 36),
          const SizedBox(height: AppSpacing.x12),
          Text(
            'Failed to load module. Please check your connection.',
            style: context.text.bodyMedium,
          ),
          const SizedBox(height: AppSpacing.x12),
          PrimaryButton(
            label: 'Retry',
            onPressed: () {
              setState(() {
                _loadedLibraries.remove(widget.loader);
                _loadFuture = _load();
              });
            },
          ),
        ],
      ),
    );
  }
}
