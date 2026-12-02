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
  String get controls => ar ? 'تحكم' : 'Controls';
  String get appsTab => ar ? 'البرامج' : 'Apps';
  String get slidesSection => ar ? 'الشرائح' : 'Slides';
  String get windowSection => ar ? 'النوافذ' : 'Windows';
  String get soundSection => ar ? 'الصوت والفيديو' : 'Sound & video';
  String get scrollSection => ar ? 'التمرير' : 'Scroll';
  String get first => ar ? 'الأولى' : 'First';
  String get last => ar ? 'الأخيرة' : 'Last';
  String get gotoSlide => ar ? 'اذهب إلى…' : 'Go to…';
  String get slideNumber => ar ? 'رقم الشريحة' : 'Slide number';
  String get go => ar ? 'اذهب' : 'Go';
  String get cancel => ar ? 'إلغاء' : 'Cancel';
  String get closeWindow => ar ? 'إغلاق الملف' : 'Close file';
  String get closeConfirmTitle =>
      ar ? 'إغلاق الملف على اللابتوب؟' : 'Close the file on the laptop?';
  String get closeConfirmBody => ar
      ? 'سيُغلق العرض أو النافذة المفتوحة. قد يسأل اللابتوب عن الحفظ.'
      : 'The open presentation or window will close. The laptop may ask to save.';
  String get switchApp => ar ? 'بدّل البرنامج' : 'Switch app';
  String get desktop => ar ? 'سطح المكتب' : 'Desktop';
  String get volUp => ar ? 'صوت +' : 'Vol +';
  String get volDown => ar ? 'صوت −' : 'Vol −';
  String get mute => ar ? 'كتم' : 'Mute';
  String get playPause => ar ? 'تشغيل/إيقاف' : 'Play/Pause';
  String get scrollUp => ar ? 'أعلى' : 'Up';
  String get scrollDown => ar ? 'أسفل' : 'Down';
  String get searchApps => ar ? 'ابحث عن برنامج' : 'Search apps';
  String get loadingApps => ar ? 'جارٍ تحميل البرامج…' : 'Loading apps…';
  String get noApps => ar ? 'لا توجد برامج مطابقة' : 'No matching apps';
  String get resetHint =>
      ar ? 'اضغط مطولاً لإعادة المؤقت' : 'Hold to reset the timer';

  String get watchGuide => ar ? 'شاهد شرح الإعداد' : 'Watch the setup guide';
  String get close => ar ? 'إغلاق' : 'Close';
  String get guideNext => ar ? 'التالي' : 'Next';

  /// Setup walkthrough: (title, body) per scene.
  List<(String, String)> get guide => ar
      ? const [
          (
            'حمّل برنامج اللابتوب',
            'مرة واحدة فقط وبوجود إنترنت: افتح github.com/AlaaBashirSaijary/slide-remote/releases على اللابتوب ونزّل الملف المناسب لنظامك. بعدها لا تحتاج إنترنت أبداً.',
          ),
          (
            'شغّل هوتسبوت الهاتف',
            'من إعدادات الهاتف فعّل نقطة الاتصال (Hotspot). لا يلزمها إنترنت.',
          ),
          (
            'صِل اللابتوب بالهوتسبوت',
            'اختر شبكة هاتفك من قائمة الواي فاي في اللابتوب.',
          ),
          (
            'شغّل البرنامج على اللابتوب',
            'ويندوز: انقر نقراً مزدوجاً على الملف. ماك: افتح Terminal وشغّله، وفعّل Accessibility وScreen Recording. لينكس: ثبّت xdotool أولاً. سيظهر رمز QR.',
          ),
          (
            'امسح رمز QR',
            'ارجع إلى هذه الشاشة ووجّه الكاميرا إلى الرمز. يتصل الهاتف تلقائياً.',
          ),
          (
            'قدّم عرضك',
            'اضغط التالي والسابق، أو اضغط على صورة شاشة اللابتوب لتنقر في نفس المكان.',
          ),
        ]
      : const [
          (
            'Get the laptop program',
            'Once, with internet: on the laptop open github.com/AlaaBashirSaijary/slide-remote/releases and download the file for your system. After that you never need internet.',
          ),
          (
            'Turn on your phone hotspot',
            'Switch on the Hotspot in your phone settings. It does not need internet.',
          ),
          (
            'Connect the laptop to it',
            'Pick your phone\'s network in the laptop Wi-Fi list.',
          ),
          (
            'Run the program on the laptop',
            'Windows: double-click the file. Mac: open Terminal and run it, then allow Accessibility and Screen Recording. Linux: install xdotool first. A QR code appears.',
          ),
          (
            'Scan the QR code',
            'Come back to this screen and point the camera at the code. The phone connects by itself.',
          ),
          (
            'Present',
            'Tap Next and Previous, or tap the laptop screen preview to click in the same spot.',
          ),
        ];
}
