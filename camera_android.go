//go:build android

package rup

// तस्बिर.खिच on Android: calls org.ratna.rup.RupCamera (camera_android.jar,
// from java/) through JNI, then waits for its result. The class lives in
// the app's own dex, so it is loaded with the app's class loader (the
// system loader that FindClass uses on our threads would not find it).

/*
#include <jni.h>
#include <stdint.h>
#include <stdlib.h>

static jclass g_cam = NULL;

static JNIEnv* cam_env(JavaVM* vm, int* attached) {
	JNIEnv* env = NULL;
	*attached = 0;
	if ((*vm)->GetEnv(vm, (void**)&env, JNI_VERSION_1_6) == JNI_OK) return env;
	if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) return NULL;
	*attached = 1;
	return env;
}

static int cam_failed(JNIEnv* env) {
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionDescribe(env);
		(*env)->ExceptionClear(env);
		return 1;
	}
	return 0;
}

// cam_class loads RupCamera with the class loader of the view's Context.
static jclass cam_class(JNIEnv* env, jobject view) {
	if (g_cam != NULL) return g_cam;
	jclass viewCls = (*env)->GetObjectClass(env, view);
	jobject ctx = (*env)->CallObjectMethod(env, view, (*env)->GetMethodID(env, viewCls, "getContext", "()Landroid/content/Context;"));
	if (cam_failed(env) || ctx == NULL) return NULL;
	jclass ctxCls = (*env)->GetObjectClass(env, ctx);
	jobject loader = (*env)->CallObjectMethod(env, ctx, (*env)->GetMethodID(env, ctxCls, "getClassLoader", "()Ljava/lang/ClassLoader;"));
	if (cam_failed(env) || loader == NULL) return NULL;
	jclass loaderCls = (*env)->FindClass(env, "java/lang/ClassLoader");
	jmethodID load = (*env)->GetMethodID(env, loaderCls, "loadClass", "(Ljava/lang/String;)Ljava/lang/Class;");
	jstring name = (*env)->NewStringUTF(env, "org.ratna.rup.RupCamera");
	jobject cls = (*env)->CallObjectMethod(env, loader, load, name);
	if (cam_failed(env) || cls == NULL) return NULL;
	g_cam = (jclass)(*env)->NewGlobalRef(env, cls);
	return g_cam;
}

// cam_take starts the camera: NULL, or an error.
static const char* cam_take(uintptr_t vmp, uintptr_t view, const char* path) {
	JavaVM* vm = (JavaVM*)vmp;
	int attached;
	JNIEnv* env = cam_env(vm, &attached);
	if (env == NULL) return "JNI attach failed";
	const char* err = NULL;
	if (view == 0) {
		err = "the window is not ready";
	} else {
		jclass cls = cam_class(env, (jobject)view);
		if (cls == NULL) {
			err = "RupCamera not found in the APK";
		} else {
			jmethodID take = (*env)->GetStaticMethodID(env, cls, "take", "(Landroid/view/View;Ljava/lang/String;)V");
			jstring js = (*env)->NewStringUTF(env, path);
			(*env)->CallStaticVoidMethod(env, cls, take, (jobject)view, js);
			(*env)->DeleteLocalRef(env, js);
			if (cam_failed(env)) err = "the camera could not start";
		}
	}
	if (attached) (*vm)->DetachCurrentThread(vm);
	return err;
}

// cam_status reads RupCamera.status (0 waiting, 1 done, 2 cancelled, 3 failed).
static int cam_status(uintptr_t vmp) {
	JavaVM* vm = (JavaVM*)vmp;
	int attached;
	JNIEnv* env = cam_env(vm, &attached);
	if (env == NULL || g_cam == NULL) return 3;
	jfieldID f = (*env)->GetStaticFieldID(env, g_cam, "status", "I");
	int s = (*env)->GetStaticIntField(env, g_cam, f);
	if (attached) (*vm)->DetachCurrentThread(vm);
	return s;
}
*/
import "C"

import (
	"errors"
	"runtime"
	"time"
	"unsafe"

	"gioui.org/app"
)

func init() {
	takePhoto = func(path string) error {
		viewMu.Lock()
		view := androidView
		viewMu.Unlock()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		cpath := C.CString(path)
		defer C.free(unsafe.Pointer(cpath))
		vm := C.uintptr_t(app.JavaVM())
		if msg := C.cam_take(vm, C.uintptr_t(view), cpath); msg != nil {
			return errors.New(C.GoString(msg))
		}
		for start := time.Now(); time.Since(start) < 15*time.Minute; {
			time.Sleep(200 * time.Millisecond)
			switch C.cam_status(vm) {
			case 1:
				return nil
			case 2:
				return errCancelled
			case 3:
				return errors.New("the camera app gave no photo")
			}
		}
		return errors.New("timed out")
	}
}
