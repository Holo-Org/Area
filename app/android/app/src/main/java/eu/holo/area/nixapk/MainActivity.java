package eu.holo.area.nixapk;

import android.content.Intent;
import android.net.Uri;
import com.getcapacitor.BridgeActivity;
import org.json.JSONObject;

// PROTOTYPE, throwaway. Hands the sign-in's deep link to the page. The real
// client would use @capacitor/app's appUrlOpen; this avoids new dependencies.
// Only the warm start is handled: the activity must still be alive.
public class MainActivity extends BridgeActivity {
  @Override
  protected void onNewIntent(Intent intent) {
    super.onNewIntent(intent);
    Uri data = intent.getData();
    if (data != null && "eu.holo.area.oidc".equals(data.getScheme())) {
      final String js =
          "window.onDeepLink && window.onDeepLink(" + JSONObject.quote(data.toString()) + ")";
      getBridge()
          .getWebView()
          .postDelayed(() -> getBridge().getWebView().evaluateJavascript(js, null), 300);
    }
  }
}
