import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/screen/node/node_lore_screen.dart';
import 'package:agent_tale_embassy_ui/view/screen/node/node_terminal_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

void main(){
 test('Terminal accepts only exact HTTPS origins',(){
 expect(terminalOrigins('https://a.test/,https://a.test,https://b.test:8443,http://c.test,https://user:pw@a.test,https://a.test/path,https://b.test?token=x'),{'https://a.test','https://b.test:8443'});
 });
 test('A conditional offer never falls back to the legacy route',()async{
 final sent=<http.Request>[];
 final api=NodeApi(baseUrl:'https://a.test',client:MockClient((r)async{sent.add(r);return http.Response('{}',404);}));
 addTearDown(api.close);
 final terms=LinkTerms(60,DateTime.utc(2030));
 final response=await api.createLink(peer:'B',tools:['crm/find'],terms:terms);
 expect(response.ok,isFalse);
 expect(sent.single.url.path,'/api/v1/links-v2');
 expect(jsonDecode(sent.single.body)['terms'],terms.toJson());
 await api.decideLink(peer:'B',decision:'counter',terms:terms,tools:['crm/find']);
 expect(sent.last.url.path,'/api/v1/links-v2/B/decision');
 await api.createLink(peer:'B',tools:['crm/find']);
 expect(sent.last.url.path,'/api/v1/links');
 expect(jsonDecode(sent.last.body),isNot(contains('terms')));
 });
 for(final width in [375,390,768,1024,1440,1920]){
 testWidgets('Node shell, dashboard, Lore and terminal at $width',(t)async{
 t.view.physicalSize=Size(width.toDouble(),900);t.view.devicePixelRatio=1;addTearDown(t.view.reset);
 final api=NodeApi(baseUrl:'https://test.example',client:MockClient((r)async=>http.Response(jsonEncode(switch(r.url.path){
 '/api/v1/node/overview'=>{'tools':5,'agreements':7,'delivered':11,'received':12,'latency_ms':{'db':21}},
 '/api/v1/health'=>{'status':'ok','db':'ok','llm':'disabled','rpc':'ok'},
 '/api/v1/setup/status'=>{'state':'registered','displayName':'Merkez'},
 '/api/v1/jobs/approvals/pending'=>{'pending_count':3},
 _=> <String,dynamic>{},
 }),200)));
 final session=NodeSession(api:api)..roles=NodeRole.values.toSet()..address='0x1234567890abcdef';
 final stream=NodeEventStream(api:api,opener:(_,__)=>const Stream.empty());
 addTearDown((){stream.dispose();session.dispose();api.close();});
 for(final (scale,theme,locale) in [(1.0,AppTheme.lightTheme,'tr'),(1.3,AppTheme.midnightTheme,'en'),(2.0,AppTheme.darkTheme,'tr')]){
 for(final (route,screen) in <(String,Widget)>[('/dashboard',const NodeDashboardScreen()),('/lore',const NodeLoreScreen()),('/terminal',const NodeTerminalScreen())]){
 await t.pumpWidget(MaterialApp(theme:theme,locale:Locale(locale),supportedLocales:AppLocalizations.supportedLocales,localizationsDelegates:AppLocalizations.localizationsDelegates,home:Scaffold(body:MediaQuery(data:MediaQueryData(size:Size(width.toDouble(),900),textScaler:TextScaler.linear(scale)),child:NodeScope(session:session,events:stream,child:NodeShell(location:route,child:screen))))));
 await t.pumpAndSettle();
 
 if(route=='/dashboard')expect(find.text('21 ms'),findsOneWidget);
 if(width/scale>=AppBreakpoints.tablet){expect(find.byIcon(Icons.account_balance_outlined),findsWidgets);}
 }
 }
 await t.pumpWidget(const SizedBox());
 });
 }
}
