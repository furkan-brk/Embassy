// Frame of a search field.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_form_fields.dart';
import 'package:flutter/material.dart';

/// Keeps the search icon fixed and gives the input the remaining width.
/// Supply a bare [AppTextField] so there is only one frame and one focus target.
class AppSearchFrame extends StatelessWidget {
  const AppSearchFrame({
    super.key,
    required this.height,
    required this.decoration,
    required this.icon,
    required this.gap,
    required this.field,
  });

  final double height;
  final BoxDecoration decoration;
  final Widget icon;
  final double gap;
  final AppTextField field;

  @override
  Widget build(BuildContext context) => Container(
        height: height,
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x14),
        decoration: decoration,
        child: Row(
          children: [icon, Gap(gap), Expanded(child: field)],
        ),
      );
}
