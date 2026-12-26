import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

final root = Directory.fromUri(Platform.script.resolve('../../../'));
final apps = root.uri.resolve('apps/');
final core = apps.resolve('packages/agent_tale_core/lib/');
final node = apps.resolve('packages/agent_tale_embassy_ui/lib/');

Map<String, dynamic> arb(String language) => jsonDecode(
      File.fromUri(core.resolve('l10n/app_$language.arb')).readAsStringSync(),
    );
final en = arb('en');
final tr = arb('tr');

void fail(String message) {
  stderr.writeln(message);
  exitCode = 1;
}

class Check extends RecursiveAstVisitor<void> {
  Check(this.path, this.unit, this.shared);
  final String path;
  final CompilationUnit unit;
  final bool shared;

  void report(AstNode node, String reason) {
    final line = unit.lineInfo.getLocation(node.offset).lineNumber;
    fail('$path:$line $reason');
  }

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    final key = node.name;
    if (key == 'embassyText') report(node, 'Use AppLocalizations');
    if (node.parent is PrefixedIdentifier ||
        node.parent is PropertyAccess ||
        node.parent is MethodInvocation) {
      if (en.containsKey(key) && !tr.containsKey(key))
        report(node, 'Missing TR: $key');
    }
    super.visitSimpleIdentifier(node);
  }

  static const attributes = {
    'label',
    'title',
    'subtitle',
    'tooltip',
    'hint',
    'hintText',
    'labelText',
    'semanticLabel',
    'semanticsLabel',
    'message',
    'helperText',
    'errorText',
    'eyebrow',
    'actionLabel',
    'confirmLabel',
    'cancelLabel',
    'placeholder',
    'description',
    'emptyMessage',
    'helper',
    'text',
  };

  bool visible(AstNode node) {
    for (var parent = node.parent; parent != null; parent = parent.parent) {
      if (parent is DefaultFormalParameter) return false;
      if (parent is NamedExpression) {
        return attributes.contains(parent.name.label.name);
      }
      if (parent is VariableDeclaration) {
        return attributes.contains(parent.name.lexeme);
      }
      if (parent is MethodDeclaration) {
        return attributes.contains(parent.name.lexeme);
      }
      if (parent is FunctionDeclaration) {
        return attributes.contains(parent.name.lexeme);
      }
      if (parent is ConditionalExpression &&
          node.offset < parent.thenExpression.offset) {
        return false;
      }
      if (parent is RecordLiteral &&
          parent.fields.length == 2 &&
          parent.fields.every((field) => field is StringLiteral)) {
        return true;
      }
      if (parent is ArgumentList) {
        final target = parent.parent;
        if (target is MethodInvocation) {
          return const {
            'Text',
            'SelectableText',
            'TextSpan',
            'InlineNote',
            'DeliveryStep',
            'tr',
            't',
            '_t',
            'error',
            'success',
            'warning'
          }.contains(target.methodName.name);
        }
        if (target is InstanceCreationExpression) {
          return const {'Text', 'SelectableText', 'InlineNote', 'DeliveryStep'}
              .contains(target.constructorName.type.name2.lexeme);
        }
        return false;
      }
      if (parent is IndexExpression ||
          parent is BinaryExpression && parent.operator.lexeme != '+' ||
          parent is InterpolationExpression ||
          parent is SwitchExpressionCase &&
              node.offset < parent.expression.offset) return false;
      if (parent is Block) break;
    }
    return false;
  }

  void inspect(AstNode node, String text) {
    if (!RegExp('[a-zA-ZçÇğĞıİöÖşŞüÜ]').hasMatch(text)) return;
    if (visible(node) ||
        (!shared &&
            RegExp('[çÇğĞıİöÖşŞüÜ]').hasMatch(text) &&
            text.length > 1)) {
      report(node, 'Localize $text');
    }
  }

  @override
  void visitSimpleStringLiteral(SimpleStringLiteral node) {
    if (node.parent is! Directive) inspect(node, node.value);
    super.visitSimpleStringLiteral(node);
  }

  @override
  void visitInterpolationString(InterpolationString node) {
    inspect(node, node.value);
    super.visitInterpolationString(node);
  }
}

void main() {
  final keys = {...en.keys, ...tr.keys}.where((k) => k.startsWith('embassy'));
  for (final k in keys) {
    if (!en.containsKey(k) ||
        !tr.containsKey(k) ||
        en[k].trim().isEmpty ||
        tr[k].trim().isEmpty) {
      fail('Missing or empty translation: $k');
      continue;
    }
    Set<String> args(String value) =>
        RegExp(r'\{(\w+)[,}]').allMatches(value).map((m) => m[1]!).toSet();
    final a = args(en[k]), b = args(tr[k]);
    if (!a.containsAll(b) || !b.containsAll(a))
      fail('Placeholder mismatch: $k');
  }
  // Keep the public validation detail wire codes and both translations
  // synchronized with the error catalogue embedded by the Go gateway.
  final details = jsonDecode(File.fromUri(root.uri.resolve(
    'services/mcpbase-service/gateway/error_details.json',
  )).readAsStringSync()) as Map<String, dynamic>;
  for (final entry in details.entries) {
    final key = 'embassyDetail' +
        entry.key
            .split('_')
            .map((word) => word[0].toUpperCase() + word.substring(1))
            .join();
    if (en[key] != entry.value['en'] || tr[key] != entry.value['tr']) {
      fail('Gateway detail mismatch: $key');
    }
  }
  final files = <Uri>{
    for (final folder in [
      'view/screen/node/',
      'view/widget/node/',
      'service/node/',
      'model/node/',
      'controller/'
    ])
      for (final file in Directory.fromUri(node.resolve(folder))
          .listSync()
          .whereType<File>())
        if (file.path.endsWith('.dart') &&
            !RegExp('mobile|qr_scanner|node_push_models')
                .hasMatch(file.uri.pathSegments.last))
          file.uri,
    node.resolve('view/node_app.dart'),
    core.resolve('embassy/embassy_error_catalogue.dart'),
    node.resolve('view/node_routes.dart'),
    node.resolve('view/widget/embassy/embassy_shared.dart'),
    apps.resolve('embassy/lib/main.dart'),
    apps.resolve('web/lib/view/widget/embassy/embassy_host.dart'),
    apps.resolve('web/lib/model/shell_nav.dart'),
    apps.resolve('web/lib/view/screen/app_shell.dart'),
    apps.resolve('web/lib/view/widget/general/global_search_field.dart'),
    apps.resolve('web/lib/view/widget/general/shell_bottom_nav.dart'),
    apps.resolve('web/lib/view/widget/shell/shell_sidebar.dart'),
    core.resolve('dungeon_master/dungeon_master_parts.dart'),
    for (final file in Directory.fromUri(core.resolve('widgets/notifications/'))
        .listSync()
        .whereType<File>())
      if (file.path.endsWith('.dart')) file.uri,
  };
  for (final uri in files) {
    final unit =
        parseString(content: File.fromUri(uri).readAsStringSync()).unit;
    unit.accept(
        Check(uri.pathSegments.last, unit, !uri.path.startsWith(node.path)));
  }
  stdout.writeln('Checked ' +
      files.length.toString() +
      ' sources and ' +
      keys.length.toString() +
      ' Embassy keys.');
}
