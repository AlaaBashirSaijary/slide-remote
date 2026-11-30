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
      ? 'وجّه الكاميرا إلى رمز QR على شاشة اللابتوب'
      : 'Point the camera at the QR code on the laptop';
  String get badCode =>
      ar ? 'هذا ليس رمز slide-remote' : 'This is not a slide-remote code';
  String get cameraDenied => ar
      ? 'الكاميرا غير مسموحة. فعّلها من إعدادات الهاتف ثم أعد فتح التطبيق.'
      : 'Camera access is off. Turn it on in phone settings, then reopen the app.';
  String get setupTitle => ar ? 'الإعداد بدون إنترنت' : 'Offline setup';
  String get step1 => ar ? 'شغّل هوتسبوت الهاتف' : 'Turn on your phone hotspot';
  String get step2 =>
      ar ? 'صِل اللابتوب بهذا الهوتسبوت' : 'Connect the laptop to it';
  String get step3 => ar
      ? 'شغّل البرنامج على اللابتوب وامسح رمزه'
      : 'Run the agent and scan its code';
  String get mirrorWaiting =>
      ar ? 'بانتظار شاشة اللابتوب…' : 'Waiting for the laptop screen…';
  String get resetHint =>
      ar ? 'اضغط مطولاً لإعادة المؤقت' : 'Hold to reset the timer';
}
