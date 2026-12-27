// One template version: its fields, its definition, an example report and
// the changes since the previous version.
part of 'node_partner_widgets.dart';

/// Detailed view and side-by-side comparison dialog for a template version.
class NodeTemplateVersionDetail extends StatefulWidget {
  const NodeTemplateVersionDetail({
    super.key,
    required this.version,
    required this.allVersions,
    required this.onClose,
  });

  final NodeTemplate version;
  final List<NodeTemplate> allVersions;
  final VoidCallback onClose;

  @override
  State<NodeTemplateVersionDetail> createState() =>
      _NodeTemplateVersionDetailState();
}

class _NodeTemplateVersionDetailState extends State<NodeTemplateVersionDetail> {
  static const int _noCompare = -1;
  late int _compareVersion;

  List<NodeTemplate> get _sorted => [
        ...widget.allVersions,
      ]..sort((a, b) => b.version.compareTo(a.version));

  List<NodeTemplate> get _otherVersions => [
        for (final t in _sorted)
          if (t.version != widget.version.version) t,
      ];

  @override
  void initState() {
    super.initState();
    final others = _otherVersions;
    if (others.isEmpty) {
      _compareVersion = _noCompare;
    } else {
      // Compare older versions against the latest version, and the latest
      // version against the immediately preceding version.
      _compareVersion = others.first.version;
    }
  }

  NodeTemplate? get _compareTarget => _compareVersion == _noCompare
      ? null
      : _otherVersions.where((t) => t.version == _compareVersion).firstOrNull;

  Widget _metaRow(
    BuildContext context, {
    required String label,
    required String left,
    String? right,
    bool mono = false,
  }) {
    final c = context.colors;
    final changed = right != null && left != right;
    final valueStyle = (mono ? context.type.monoMicro : context.text.bodySmall!)
        .copyWith(color: changed ? c.warning : c.textH);
    return Container(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: c.hairline)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 140,
            child: Text(label, style: context.type.small),
          ),
          const Gap(AppSpacing.x12),
          Expanded(
            child: SelectableText(
              left.isEmpty ? '—' : left,
              style: valueStyle,
            ),
          ),
          if (right != null) ...[
            const Gap(AppSpacing.x16),
            Expanded(
              child: SelectableText(
                right.isEmpty ? '—' : right,
                style: (mono ? context.type.monoMicro : context.text.bodySmall!)
                    .copyWith(color: changed ? c.textH : c.textM),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _diffLineCell(
    BuildContext context, {
    required int? lineNo,
    required String? text,
    required TemplateDiffKind kind,
  }) {
    final c = context.colors;
    final Color? bg = switch (kind) {
      TemplateDiffKind.added => c.success.withValues(alpha: 0.14),
      TemplateDiffKind.removed => c.error.withValues(alpha: 0.14),
      TemplateDiffKind.equal =>
        text == null ? c.hairline.withValues(alpha: 0.35) : null,
    };
    final Color? bar = switch (kind) {
      TemplateDiffKind.added => c.success,
      TemplateDiffKind.removed => c.error,
      TemplateDiffKind.equal => null,
    };
    final prefix = switch (kind) {
      TemplateDiffKind.added => '+',
      TemplateDiffKind.removed => '-',
      TemplateDiffKind.equal => ' ',
    };
    final prefixColor = switch (kind) {
      TemplateDiffKind.added => c.success,
      TemplateDiffKind.removed => c.error,
      TemplateDiffKind.equal => c.textM,
    };
    final textColor = switch (kind) {
      TemplateDiffKind.added => c.success,
      TemplateDiffKind.removed => c.error,
      TemplateDiffKind.equal => c.textH,
    };
    return Container(
      constraints: const BoxConstraints(minHeight: AppSpacing.x20),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x8,
        vertical: AppSpacing.x2,
      ),
      decoration: BoxDecoration(
        color: bg,
        border:
            bar == null ? null : Border(left: BorderSide(color: bar, width: 2)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: AppSpacing.x24,
            child: Text(
              lineNo == null ? '' : '$lineNo',
              textAlign: TextAlign.end,
              style: context.type.monoMicro.copyWith(color: c.textM),
            ),
          ),
          const Gap(AppSpacing.x6),
          SizedBox(
            width: AppSpacing.x12,
            child: Text(
              text == null ? '' : prefix,
              style: context.type.monoMicro.copyWith(
                color: prefixColor,
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
          Expanded(
            child: text == null
                ? const SizedBox.shrink()
                : SelectableText(
                    text,
                    style: context.type.monoMicro.copyWith(
                      color: textColor,
                      fontWeight: kind == TemplateDiffKind.equal
                          ? FontWeight.w400
                          : FontWeight.w600,
                    ),
                  ),
          ),
        ],
      ),
    );
  }

  Widget _sideBySideDiffBox(
    BuildContext context, {
    required String leftHeading,
    required String rightHeading,
    required List<TemplateDiffRow> rows,
    required bool mobile,
  }) {
    final c = context.colors;
    if (mobile) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            [leftHeading, rightHeading].join(' ↔ '),
            style: context.type.monoCaps,
          ),
          const Gap(AppSpacing.x6),
          Container(
            constraints: const BoxConstraints(maxHeight: 260),
            decoration: BoxDecoration(
              color: c.bg,
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(color: c.hairline),
            ),
            child: ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.md),
              child: SingleChildScrollView(
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (final row in rows) ...[
                      if (row.leftKind == TemplateDiffKind.equal &&
                          row.rightKind == TemplateDiffKind.equal)
                        _diffLineCell(
                          context,
                          lineNo: row.leftLine,
                          text: row.leftText,
                          kind: TemplateDiffKind.equal,
                        )
                      else ...[
                        if (row.rightText != null)
                          _diffLineCell(
                            context,
                            lineNo: row.rightLine,
                            text: row.rightText,
                            kind: row.rightKind,
                          ),
                        if (row.leftText != null)
                          _diffLineCell(
                            context,
                            lineNo: row.leftLine,
                            text: row.leftText,
                            kind: row.leftKind,
                          ),
                      ],
                    ],
                  ],
                ),
              ),
            ),
          ),
        ],
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(child: Text(leftHeading, style: context.type.monoCaps)),
            const Gap(AppSpacing.x12),
            Expanded(child: Text(rightHeading, style: context.type.monoCaps)),
          ],
        ),
        const Gap(AppSpacing.x6),
        Container(
          constraints: const BoxConstraints(maxHeight: 260),
          decoration: BoxDecoration(
            color: c.bg,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(AppRadius.md),
            child: SingleChildScrollView(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final row in rows)
                    IntrinsicHeight(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Expanded(
                            child: _diffLineCell(
                              context,
                              lineNo: row.leftLine,
                              text: row.leftText,
                              kind: row.leftKind,
                            ),
                          ),
                          VerticalDivider(
                            width: AppSpacing.x1,
                            color: c.hairline,
                          ),
                          Expanded(
                            child: _diffLineCell(
                              context,
                              lineNo: row.rightLine,
                              text: row.rightText,
                              kind: row.rightKind,
                            ),
                          ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _definitionBox(
    BuildContext context, {
    required String heading,
    required String content,
  }) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(heading, style: context.type.monoCaps),
        const Gap(AppSpacing.x6),
        Container(
          constraints: const BoxConstraints(maxHeight: 220),
          padding: const EdgeInsets.all(AppSpacing.x12),
          decoration: BoxDecoration(
            color: c.bg,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: SingleChildScrollView(
            child: SelectableText(
              content,
              style: context.type.monoMicro.copyWith(color: c.textH),
            ),
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final v = widget.version;
    final sorted = _sorted;
    final latestVersion = sorted.isNotEmpty ? sorted.first.version : v.version;
    final isLatest = v.version == latestVersion;
    final others = _otherVersions;
    final compare = _compareTarget;
    final diff = compare == null ? null : diffTemplateFields(v, compare);
    final hasFieldDiff = diff != null &&
        (diff.added.isNotEmpty ||
            diff.removed.isNotEmpty ||
            diff.changed.isNotEmpty);

    return ColoredBox(
      color: c.elevated,
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(AppSpacing.x24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        [v.templateId, l.embassyTplVersion(v.version)]
                            .join(' · '),
                        style: context.type.monoCaps,
                      ),
                      const Gap(AppSpacing.x4),
                      Wrap(
                        spacing: AppSpacing.x10,
                        runSpacing: AppSpacing.x4,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: [
                          Text(
                            v.name.isNotEmpty ? v.name : v.templateId,
                            style: context.type.h3,
                          ),
                          NodeStatusLabel(
                            label: isLatest
                                ? context.l10n.embassyPartnerLatest
                                : context.l10n.embassyPartnerOlderVersion,
                            color: isLatest ? c.success : c.textM,
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
                const Gap(AppSpacing.x12),
                AppIconButton(
                  icon: LineIconGlyph.close,
                  tooltip: l.embassyProposeCloseTooltip,
                  onPressed: widget.onClose,
                ),
              ],
            ),
            if (others.isNotEmpty) ...[
              const Gap(AppSpacing.x14),
              LayoutBuilder(
                builder: (context, box) {
                  final dropdown = SizedBox(
                    width: AppBreakpoints.isMobile(box.maxWidth)
                        ? box.maxWidth
                        : 320,
                    child: AppDropdown<int>(
                      label: context.l10n.embassyPartnerCompareWith,
                      value: _compareVersion,
                      items: [
                        AppDropdownItem(
                          _noCompare,
                          context
                              .l10n.embassyPartnerNoComparisonThisVersionOnly,
                        ),
                        for (final o in others)
                          AppDropdownItem(
                            o.version,
                            '${context.l10n.embassyUiVersionTitle(o.version, o.name.isNotEmpty ? o.name : o.templateId)}'
                            '${o.version == latestVersion ? context.l10n.embassyPartnerLatestDetail : ''}',
                          ),
                      ],
                      onChanged: (val) {
                        if (val != null) setState(() => _compareVersion = val);
                      },
                    ),
                  );
                  return Align(
                    alignment: AlignmentDirectional.centerStart,
                    child: dropdown,
                  );
                },
              ),
            ],
            const Gap(AppSpacing.x14),
            Divider(height: AppSpacing.x1, color: c.hairline),
            const Gap(AppSpacing.x10),
            if (compare != null)
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.x4),
                child: Row(
                  children: [
                    SizedBox(
                      width: 140,
                      child: Text(
                        context.l10n.embassyPartnerFIELD,
                        style: context.type.monoCaps,
                      ),
                    ),
                    const Gap(AppSpacing.x12),
                    Expanded(
                      child: Text(
                        [
                          l.embassyTplVersion(v.version),
                          context.l10n.embassyPartnerSelected,
                        ].join(' '),
                        style: context.type.monoCaps.copyWith(color: c.textH),
                      ),
                    ),
                    const Gap(AppSpacing.x16),
                    Expanded(
                      child: Text(
                        [
                          l.embassyTplVersion(compare.version),
                          context.l10n.embassyPartnerCompare,
                        ].join(' '),
                        style: context.type.monoCaps,
                      ),
                    ),
                  ],
                ),
              ),
            _metaRow(
              context,
              label: l.embassyTplName,
              left: v.name,
              right: compare?.name,
            ),
            _metaRow(
              context,
              label: l.embassyTplPurpose,
              left: v.purpose,
              right: compare?.purpose,
            ),
            _metaRow(
              context,
              label: l.embassyTplFormat,
              left: v.format.toUpperCase(),
              right: compare?.format.toUpperCase(),
            ),
            _metaRow(
              context,
              label: l.embassyTplMaxBytes,
              left: '${v.maxBytes}',
              right: compare == null ? null : '${compare.maxBytes}',
            ),
            if (v.createdAt != null || compare?.createdAt != null)
              _metaRow(
                context,
                label: context.l10n.embassyPartnerCreated,
                left: nodeDateTime(context, v.createdAt),
                right: compare == null
                    ? null
                    : nodeDateTime(context, compare.createdAt),
              ),
            _metaRow(
              context,
              label: l.embassyAgrTemplateHash,
              left: v.templateHash,
              right: compare?.templateHash,
              mono: true,
            ),
            if (diff != null) ...[
              const Gap(AppSpacing.x14),
              Text(
                context.l10n.embassyPartnerFIELDCHANGES,
                style: context.type.monoCaps,
              ),
              const Gap(AppSpacing.x6),
              if (!hasFieldDiff)
                Text(
                  context.l10n.embassyPartnerNoFieldOrColumnDifferences,
                  style: context.type.small,
                )
              else
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x10),
                  decoration: BoxDecoration(
                    color: c.bg,
                    borderRadius: BorderRadius.circular(AppRadius.md),
                    border: Border.all(color: c.hairline),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final a in diff.added)
                        Container(
                          margin: const EdgeInsets.only(bottom: AppSpacing.x4),
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x8,
                            vertical: AppSpacing.x4,
                          ),
                          decoration: BoxDecoration(
                            color: c.success.withValues(alpha: 0.14),
                            border: Border(
                              left: BorderSide(color: c.success, width: 2),
                            ),
                          ),
                          child: Text(
                            ['+ $a', '(${l.embassyTplVersion(v.version)})']
                                .join('  '),
                            style: context.type.monoMicro.copyWith(
                              color: c.success,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      for (final r in diff.removed)
                        Container(
                          margin: const EdgeInsets.only(bottom: AppSpacing.x4),
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x8,
                            vertical: AppSpacing.x4,
                          ),
                          decoration: BoxDecoration(
                            color: c.error.withValues(alpha: 0.14),
                            border: Border(
                              left: BorderSide(color: c.error, width: 2),
                            ),
                          ),
                          child: Text(
                            [
                              '- $r',
                              '(${l.embassyTplVersion(compare!.version)})',
                            ].join('  '),
                            style: context.type.monoMicro.copyWith(
                              color: c.error,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      for (final ch in diff.changed)
                        Container(
                          margin: const EdgeInsets.only(bottom: AppSpacing.x4),
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x8,
                            vertical: AppSpacing.x4,
                          ),
                          decoration: BoxDecoration(
                            color: c.warning.withValues(alpha: 0.14),
                            border: Border(
                              left: BorderSide(color: c.warning, width: 2),
                            ),
                          ),
                          child: Text(
                            [
                              '~ ${ch.name}: ${ch.baselineSpec}',
                              ch.selectedSpec,
                            ].join(' → '),
                            style: context.type.monoMicro.copyWith(
                              color: c.warning,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
            ],
            const Gap(AppSpacing.x14),
            LayoutBuilder(
              builder: (context, box) {
                final leftText = formatTemplateDefinitionText(v);
                final leftHeading =
                    '${v.format.toUpperCase()} · ${l.embassyTplVersion(v.version)}';
                if (compare == null) {
                  return _definitionBox(
                    context,
                    heading: leftHeading,
                    content: leftText,
                  );
                }
                final rightText = formatTemplateDefinitionText(compare);
                final rightHeading =
                    '${compare.format.toUpperCase()} · ${l.embassyTplVersion(compare.version)}';
                final diffRows = diffTemplateDefinitionLines(
                  leftText,
                  rightText,
                );
                return _sideBySideDiffBox(
                  context,
                  leftHeading: leftHeading,
                  rightHeading: rightHeading,
                  rows: diffRows,
                  mobile: AppBreakpoints.isMobile(box.maxWidth),
                );
              },
            ),
            const Gap(AppSpacing.x16),
            Align(
              alignment: AlignmentDirectional.centerEnd,
              child: SecondaryButton(
                label: l.commonClose,
                size: AppButtonSize.compact,
                onPressed: widget.onClose,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
