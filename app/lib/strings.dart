import 'package:flutter/widgets.dart';

class Strings {
  final bool ar;
  const Strings(this.ar);
  static Strings of(BuildContext c) =>
      Strings(Localizations.localeOf(c).languageCode == 'ar');

  String get title => ar ? 'ريموت العرض' : 'Slide Remote';
  String get next => ar ? 'التالي' : 'Next';
  String get prev => ar ? 'السابق' : 'Previous';
  String get start => ar ? 'بدء العرض' : 'Start';
  String get stop => ar ? 'إنهاء' : 'Stop';
  String get blank => ar ? 'شاشة سوداء' : 'Blank';
  String get connected => ar ? 'متصل' : 'Connected';
  String get connecting => ar ? 'جارٍ الاتصال…' : 'Connecting…';
  String get disconnected => ar ? 'غير متصل' : 'Disconnected';
  String get scanHint => ar
      ? 'امسح رمز QR الظاهر على شاشة اللابتوب'
      : 'Scan the QR code shown on the laptop';
  String get badCode => ar ? 'رمز غير صالح' : 'Not a slide-remote code';
}
