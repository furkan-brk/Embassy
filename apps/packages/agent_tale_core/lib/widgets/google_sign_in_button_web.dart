// Google's own button in the browser.
import 'package:flutter/widgets.dart';
import 'package:google_sign_in_web/web_only.dart' as google_web;

Widget renderGsiButton() => google_web.renderButton(
      configuration: google_web.GSIButtonConfiguration(
        type: google_web.GSIButtonType.standard,
        size: google_web.GSIButtonSize.large,
        shape: google_web.GSIButtonShape.rectangular,
        minimumWidth: 360,
      ),
    );
