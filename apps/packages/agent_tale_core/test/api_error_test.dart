// Raw API errors are classified before they reach a snackbar (v3.222), so a
// Turkish UI never shows "Could not reach the guild registry — try again.".

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('classifies the strings API helpers and services actually return', () {
    expect(
      classifyApiError('Could not reach the guild registry — try again.'),
      ApiErrorKind.network,
    );
    expect(
      classifyApiError('guild is full (max 7 shared agents)'),
      ApiErrorKind.full,
    );
    expect(classifyApiError('missing wallet header'), ApiErrorKind.auth);
    expect(classifyApiError('unauthorized'), ApiErrorKind.forbidden);
    expect(
      classifyApiError('join the guild before adding agents'),
      ApiErrorKind.forbidden,
    );
    expect(classifyApiError('agent not in guild'), ApiErrorKind.unknown);
    expect(classifyApiError('guild not found'), ApiErrorKind.notFound);
    expect(classifyApiError('insufficient credits'), ApiErrorKind.credits);
    expect(
      classifyApiError('workflow must have at least 1 end node'),
      ApiErrorKind.unknown,
    );
    expect(classifyApiError(null), ApiErrorKind.unknown);
  });

  testWidgets('unknown errors use the fallback, optionally with detail',
      (t) async {
    late BuildContext ctx;
    await t.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Builder(
          builder: (c) {
            ctx = c;
            return const SizedBox();
          },
        ),
      ),
    );
    expect(
      apiErrorMessage(
        ctx,
        'must have at least 1 end node',
        fallback: 'Save failed.',
      ),
      'Save failed.',
    );
    expect(
      apiErrorMessage(
        ctx,
        'must have at least 1 end node',
        fallback: 'Save failed.',
        keepDetail: true,
      ),
      'Save failed. must have at least 1 end node',
    );
    expect(
      apiErrorMessage(ctx, 'Could not reach the guild registry'),
      ctx.l10n.apiErrorNetwork,
    );
  });
}
