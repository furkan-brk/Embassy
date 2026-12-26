import 'package:agent_tale_core/l10n/gen/app_localizations.dart';
import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child, {double width = 900}) => MaterialApp(
      theme: AppTheme.darkTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: MediaQuery(
        data: MediaQueryData(size: Size(width, 800)),
        child:
            Scaffold(body: Center(child: SizedBox(width: width, child: child))),
      ),
    );

void main() {
  group('paginationPageCount', () {
    test('rounds up and handles empty', () {
      expect(paginationPageCount(0, 24), 0);
      expect(paginationPageCount(24, 24), 1);
      expect(paginationPageCount(25, 24), 2);
      expect(paginationPageCount(100, 0), 0);
    });
  });

  group('paginationItems', () {
    test('few pages are all listed', () {
      expect(paginationItems(1, 1), [1]);
      expect(paginationItems(3, 7), [1, 2, 3, 4, 5, 6, 7]);
    });
    test('many pages elide with ellipsis', () {
      expect(paginationItems(1, 20), [1, 2, 3, 4, 5, null, 20]);
      expect(paginationItems(10, 20), [1, null, 9, 10, 11, null, 20]);
      expect(paginationItems(20, 20), [1, null, 16, 17, 18, 19, 20]);
    });
  });

  group('AppPagination', () {
    testWidgets('hidden for a single page', (t) async {
      await t.pumpWidget(
        _host(
          AppPagination(page: 1, pageCount: 1, onPageChanged: (_) {}),
        ),
      );
      expect(find.byType(AppChip), findsNothing);
    });

    testWidgets('tapping a number and next/prev reports the page', (t) async {
      final seen = <int>[];
      await t.pumpWidget(
        _host(
          AppPagination(
            page: 2,
            pageCount: 5,
            totalItems: 110,
            pageSize: 24,
            onPageChanged: seen.add,
          ),
        ),
      );
      expect(find.text('25–48 of 110'), findsOneWidget);
      await t.tap(find.text('4'));
      await t.tap(find.bySemanticsLabel('Next page'));
      await t.tap(find.bySemanticsLabel('Previous page'));
      expect(seen, [4, 3, 1]);
    });

    testWidgets('prev is disabled on the first page', (t) async {
      final seen = <int>[];
      await t.pumpWidget(
        _host(
          AppPagination(page: 1, pageCount: 3, onPageChanged: seen.add),
        ),
      );
      await t.tap(find.bySemanticsLabel('Previous page'));
      expect(seen, isEmpty);
    });

    testWidgets('compact on mobile: "n / N" instead of chips', (t) async {
      await t.pumpWidget(
        _host(
          AppPagination(
            page: 2,
            pageCount: 9,
            totalItems: 200,
            pageSize: 24,
            onPageChanged: (_) {},
          ),
          width: 360,
        ),
      );
      expect(find.text('2 / 9'), findsOneWidget);
      expect(find.byType(AppChip), findsNothing);
    });
  });
}
