// A section that opens on demand.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

/// Keeps long forms out of the way while browsing lists.
class NodeExpandableSection extends StatefulWidget {
  const NodeExpandableSection({
    super.key,
    required this.label,
    required this.child,
    this.initiallyOpen = true,
    this.compactOnly = false,
    this.maintainState = false,
    this.topGap = AppSpacing.x28,
  });
  final String label;
  final Widget child;
  final bool initiallyOpen;
  final bool compactOnly;
  final bool maintainState;
  final double topGap;

  @override
  State<NodeExpandableSection> createState() => _NodeExpandableSectionState();
}

class _NodeExpandableSectionState extends State<NodeExpandableSection> {
  late bool _open = widget.initiallyOpen;
  @override
  Widget build(BuildContext context) {
    final material = MaterialLocalizations.of(context);
    return LayoutBuilder(
      builder: (context, box) {
        final collapsible = !widget.compactOnly ||
            AppBreakpoints.isMobile(
              box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
            );
        return ModuleSection(
          label: widget.label,
          topGap: widget.topGap,
          trailing: !collapsible
              ? null
              : Semantics(
                  expanded: _open,
                  child: AppIconButton(
                    icon: _open ? LineIconGlyph.minus : LineIconGlyph.plus,
                    tooltip:
                        '${_open ? material.expandedIconTapHint : material.collapsedIconTapHint} · ${widget.label}',
                    onPressed: () => setState(() => _open = !_open),
                  ),
                ),
          child: Visibility(
            visible: !collapsible || _open,
            maintainState: widget.maintainState,
            child: widget.child,
          ),
        );
      },
    );
  }
}
