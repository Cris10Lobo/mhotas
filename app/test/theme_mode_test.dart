import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mhotas/state/settings.dart';
import 'package:mhotas/ui/settings_screen.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  testWidgets('Dark segment switches the theme and persists', (tester) async {
    SharedPreferences.setMockInitialValues({});

    await tester.pumpWidget(ProviderScope(
      child: Consumer(
        builder: (context, ref, _) => MaterialApp(
          theme: ThemeData(),
          darkTheme: ThemeData(brightness: Brightness.dark),
          themeMode: ref.watch(themeModeProvider),
          home: const SettingsScreen(),
        ),
      ),
    ));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.text('Dark'));
    await tester.tap(find.text('Dark'));
    await tester.pumpAndSettle();

    final context = tester.element(find.byType(SettingsScreen));
    expect(Theme.of(context).brightness, Brightness.dark);
    final prefs = await SharedPreferences.getInstance();
    expect(prefs.getString('mhotas.themeMode'), 'dark');
  });
}
