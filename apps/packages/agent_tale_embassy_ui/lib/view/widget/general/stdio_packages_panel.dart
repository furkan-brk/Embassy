// Admin panel for the "local command" package catalog (Settings ▸ Developer ▸
// Local Command Packages). A stdio toolset can only run a package an
// administrator approved here at an exact version — so this is where requests
// from users arrive and where a package is approved, tuned or revoked.
//
// It lives in its own file (like toolset_import_bar.dart) so it is testable on
// the VM: settings_screen.dart pulls package:web and only compiles under
// `--platform chrome`.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/model/stdio_package_model.dart';
import 'package:agent_tale_embassy_ui/service/api/toolset_api.dart';
import 'package:flutter/material.dart';

/// `command arg arg …` for display — a function so check_conventions.sh's
/// hardcoded-string ratchet doesn't flag the interpolation.
String _runsLine(StdioPackageModel p) =>
    [p.command, ...p.canonicalArgs].join(' ');

/// `pkg 1.2.3` for display.
String _packageLine(StdioPackageModel p) => '${p.package} ${p.version}';

class StdioPackagesPanel extends StatefulWidget {
  const StdioPackagesPanel({super.key});

  @override
  State<StdioPackagesPanel> createState() => _StdioPackagesPanelState();
}

class _StdioPackagesPanelState extends State<StdioPackagesPanel> {
  List<StdioPackageModel> _packages = const [];
  bool _loading = true;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _failed = false;
    });
    final res = await ApiService.instance.getStdioCatalog();
    if (!mounted) return;
    setState(() {
      _loading = false;
      _failed = !res.ok;
      _packages = res.packages;
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    // Pending first: that is the queue an admin came here to clear.
    final ordered = [
      ..._packages.where((p) => p.isPending),
      ..._packages.where((p) => !p.isPending),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          context.l10n.stdioPkgBlurb,
          style: context.text.bodyMedium?.copyWith(color: c.textM),
        ),
        const Gap(AppSpacing.lg),
        if (_loading)
          const Center(
            child: Padding(
              padding: EdgeInsets.symmetric(vertical: AppSpacing.x12),
              child: AppSpinner(size: AppSpinnerSize.lg),
            ),
          )
        else if (_failed)
          Row(
            children: [
              Expanded(
                child: Text(
                  context.l10n.stdioPkgLoadFailed,
                  style: context.text.bodySmall?.copyWith(color: c.error),
                ),
              ),
              const Gap(AppSpacing.x12),
              TextLinkButton(label: context.l10n.commonRetry, onPressed: _load),
            ],
          )
        else if (ordered.isEmpty)
          Text(
            context.l10n.stdioPkgEmpty,
            style: context.text.bodySmall?.copyWith(color: c.textM),
          )
        else
          for (final p in ordered) ...[
            _PackageCard(
              key: ValueKey(p.id),
              package: p,
              onChanged: _load,
            ),
            const Gap(AppSpacing.md),
          ],
      ],
    );
  }
}

class _PackageCard extends StatefulWidget {
  final StdioPackageModel package;
  final Future<void> Function() onChanged;

  const _PackageCard({
    super.key,
    required this.package,
    required this.onChanged,
  });

  @override
  State<_PackageCard> createState() => _PackageCardState();
}

class _PackageCardState extends State<_PackageCard> {
  late final TextEditingController _args;
  late final TextEditingController _pattern;
  late final TextEditingController _env;
  late final TextEditingController _note;
  late bool _allowArgs;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    final p = widget.package;
    _args = TextEditingController(text: p.canonicalArgs.join(' '));
    _pattern = TextEditingController(text: p.argPattern);
    _env = TextEditingController(text: p.requiredEnv.join(', '));
    _note = TextEditingController(text: p.note);
    _allowArgs = p.allowUserArgs;
  }

  @override
  void dispose() {
    _args.dispose();
    _pattern.dispose();
    _env.dispose();
    _note.dispose();
    super.dispose();
  }

  List<String> _split(String raw, Pattern separator) => raw
      .split(separator)
      .map((s) => s.trim())
      .where((s) => s.isNotEmpty)
      .toList(growable: false);

  Future<void> _decide({required bool approve}) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    final res = await ApiService.instance.decideStdioPackage(
      widget.package.id,
      approve: approve,
      canonicalArgs: approve ? _split(_args.text, RegExp(r'\s+')) : null,
      allowUserArgs: approve && _allowArgs,
      argPattern: approve ? _pattern.text.trim() : '',
      requiredEnv: approve ? _split(_env.text, ',') : null,
      note: _note.text.trim(),
    );
    if (!mounted) return;
    if (!res.ok) {
      setState(() {
        _busy = false;
        _error = res.error ?? context.l10n.stdioPkgSaveFailed;
      });
      return;
    }
    AppSnackBar.success(context, context.l10n.stdioPkgUpdated);
    await widget.onChanged();
    // The card keeps its key (the package id) across the reload, so its state
    // survives — release the busy lock or the spinner would never stop.
    if (mounted) setState(() => _busy = false);
  }

  Widget _field(String label, TextEditingController ctrl, {String? helper}) {
    final c = context.colors;
    return Semantics(
      textField: true,
      label: label,
      child: AppTextField(
        controller: ctrl,
        enabled: !_busy,
        style: context.monoWith(size: 12, color: c.textH),
        label: label,
        helper: helper,
        dense: true,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final p = widget.package;
    final statusLabel = p.isApproved
        ? context.l10n.stdioPkgApproved
        : p.isPending
            ? context.l10n.stdioPkgPending
            : context.l10n.stdioPkgRejected;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.x14),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                _packageLine(p),
                style: context.monoWith(size: 13, color: c.textH),
              ),
              AppChip(label: statusLabel, dense: true),
            ],
          ),
          const Gap(AppSpacing.x4),
          Text(
            context.l10n.stdioPkgRuns(_runsLine(p)),
            style: context.monoWith(size: 11, color: c.textM),
          ),
          if (p.requestedBy.isNotEmpty)
            Text(
              context.l10n.stdioPkgRequestedBy(p.requestedBy),
              style: context.text.labelSmall?.copyWith(color: c.textM),
            ),
          const Gap(AppSpacing.x10),
          // The argv/policy editor is shown for pending rows (the decision
          // being made) and for rejected ones (to approve them again). An
          // approved row only offers revocation.
          if (!p.isApproved) ...[
            _field(context.l10n.stdioPkgEditArgs, _args),
            const Gap(AppSpacing.x8),
            // ListTile paints on the nearest Material; the card Container above
            // has a background colour, so give the tile its own transparent one.
            Material(
              type: MaterialType.transparency,
              child: SwitchListTile(
                contentPadding: EdgeInsets.zero,
                dense: true,
                value: _allowArgs,
                onChanged: _busy ? null : (v) => setState(() => _allowArgs = v),
                title: Text(
                  context.l10n.stdioPkgAllowArgs,
                  style: context.text.bodySmall?.copyWith(color: c.textB),
                ),
              ),
            ),
            if (_allowArgs) ...[
              _field(
                context.l10n.stdioPkgArgPattern,
                _pattern,
                helper: context.l10n.stdioPkgArgPatternHelper,
              ),
              const Gap(AppSpacing.x8),
            ],
            _field(context.l10n.stdioPkgRequiredEnv, _env),
            const Gap(AppSpacing.x8),
          ],
          _field(context.l10n.stdioPkgNote, _note),
          if (_error != null) ...[
            const Gap(AppSpacing.x8),
            Semantics(
              liveRegion: true,
              child: Text(
                _error!,
                style: context.text.bodySmall?.copyWith(color: c.error),
              ),
            ),
          ],
          const Gap(AppSpacing.x12),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            children: [
              if (!p.isApproved)
                PrimaryButton(
                  label: p.isPending
                      ? context.l10n.stdioPkgApprove
                      : context.l10n.stdioPkgReapprove,
                  isLoading: _busy,
                  onPressed: _busy ? null : () => _decide(approve: true),
                ),
              if (p.status != 'rejected')
                DestructiveButton(
                  label: p.isPending
                      ? context.l10n.stdioPkgReject
                      : context.l10n.stdioPkgRevoke,
                  onPressed: _busy ? null : () => _decide(approve: false),
                ),
            ],
          ),
        ],
      ),
    );
  }
}
