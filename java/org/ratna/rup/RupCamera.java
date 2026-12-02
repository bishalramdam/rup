// तस्बिर.खिच on Android: take a photo with the phone's camera app.
//
// Gio's activity doesn't pass activity results on, so (like
// gioui.org/x/explorer) a headless Fragment starts the camera and receives
// the result. The camera app writes the full-size photo into a temporary
// MediaStore entry (allowed without any permission since Android 10, and
// no CAMERA permission is needed: the camera app takes the picture). We
// copy it into the app's private file, then delete the entry, so nothing
// stays in the user's gallery.
//
// Go polls `status` (0 waiting, 1 done, 2 cancelled, 3 failed); camera_android.go.
//
// Build: ../../../../build-java.sh  →  rup/camera_android.jar (gogio adds it to the APK)

package org.ratna.rup;

import android.app.Activity;
import android.app.Fragment;
import android.content.ContentResolver;
import android.content.ContentValues;
import android.content.Intent;
import android.net.Uri;
import android.provider.MediaStore;
import android.view.View;

import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

@SuppressWarnings("deprecation")
public class RupCamera {
    public static volatile int status = 0;
    public static volatile String error = "";
    static Uri pending;
    static String outPath;
    static final int REQUEST = 7302;

    public static class Frag extends Fragment {
        @Override
        public void onActivityResult(int requestCode, int resultCode, Intent data) {
            super.onActivityResult(requestCode, resultCode, data);
            if (requestCode != REQUEST) return;
            Activity act = getActivity();
            ContentResolver r = act.getContentResolver();
            try {
                if (resultCode != Activity.RESULT_OK) {
                    status = 2;
                } else {
                    InputStream in = r.openInputStream(pending);
                    OutputStream out = new FileOutputStream(outPath);
                    byte[] buf = new byte[65536];
                    int n;
                    while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
                    in.close();
                    out.close();
                    status = 1;
                }
            } catch (Exception e) {
                error = e.toString();
                status = 3;
            } finally {
                try {
                    if (pending != null) r.delete(pending, null, null);
                } catch (Exception e) {
                    // the entry may already be gone
                }
                pending = null;
                act.getFragmentManager().beginTransaction().remove(this).commitAllowingStateLoss();
            }
        }
    }

    public static void take(final View view, final String path) {
        status = 0;
        error = "";
        outPath = path;
        final Activity act = (Activity) view.getContext();
        act.runOnUiThread(new Runnable() {
            public void run() {
                try {
                    ContentValues v = new ContentValues();
                    v.put(MediaStore.Images.Media.DISPLAY_NAME, "boli-" + System.currentTimeMillis() + ".jpg");
                    v.put(MediaStore.Images.Media.MIME_TYPE, "image/jpeg");
                    v.put(MediaStore.Images.Media.RELATIVE_PATH, "Pictures/Boli");
                    pending = act.getContentResolver().insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, v);
                    Frag f = new Frag();
                    act.getFragmentManager().beginTransaction().add(f, "rup-camera").commitNow();
                    Intent i = new Intent(MediaStore.ACTION_IMAGE_CAPTURE);
                    i.putExtra(MediaStore.EXTRA_OUTPUT, pending);
                    i.addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION);
                    f.startActivityForResult(i, REQUEST);
                } catch (Exception e) {
                    error = e.toString();
                    status = 3;
                }
            }
        });
    }
}
