//go:build android

package rup

// आवाज on Android: android.media.MediaPlayer through JNI. This is रूप's
// first layer-3 feature (docs/ARCHITECTURE.md): Go reaches the Java
// framework through the JavaVM that Gio gives us (app.JavaVM).
//
// MediaPlayer is a framework class, so FindClass works from any attached
// thread (the system class loader knows it). A MediaPlayer made on a thread
// without a Looper uses the main Looper for its events, which is fine: we
// don't listen to any.

/*
#include <jni.h>
#include <stdint.h>
#include <stdlib.h>

static jobject g_player = NULL;

static const char* rup_exception(JNIEnv* env, const char* what) {
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionDescribe(env); // to logcat
		(*env)->ExceptionClear(env);
		return what;
	}
	return NULL;
}

static JNIEnv* rup_env(JavaVM* vm, int* attached) {
	JNIEnv* env = NULL;
	*attached = 0;
	if ((*vm)->GetEnv(vm, (void**)&env, JNI_VERSION_1_6) == JNI_OK) return env;
	if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) return NULL;
	*attached = 1;
	return env;
}

// rup_release stops and frees the current player, if any.
static void rup_release(JNIEnv* env) {
	if (g_player == NULL) return;
	jclass cls = (*env)->GetObjectClass(env, g_player);
	jmethodID stop = (*env)->GetMethodID(env, cls, "stop", "()V");
	jmethodID release = (*env)->GetMethodID(env, cls, "release", "()V");
	(*env)->CallVoidMethod(env, g_player, stop);
	(*env)->ExceptionClear(env); // stop() throws if it never started: fine
	(*env)->CallVoidMethod(env, g_player, release);
	(*env)->ExceptionClear(env);
	(*env)->DeleteGlobalRef(env, g_player);
	(*env)->DeleteLocalRef(env, cls);
	g_player = NULL;
}

static const char* rup_play(uintptr_t vmp, const char* path, int* durMs) {
	JavaVM* vm = (JavaVM*)vmp;
	int attached;
	JNIEnv* env = rup_env(vm, &attached);
	if (env == NULL) return "JNI: thread attach failed";
	const char* err = NULL;
	rup_release(env);

	jclass cls = (*env)->FindClass(env, "android/media/MediaPlayer");
	if ((err = rup_exception(env, "MediaPlayer class not found")) != NULL || cls == NULL) goto done;
	jmethodID ctor = (*env)->GetMethodID(env, cls, "<init>", "()V");
	jmethodID setSource = (*env)->GetMethodID(env, cls, "setDataSource", "(Ljava/lang/String;)V");
	jmethodID prepare = (*env)->GetMethodID(env, cls, "prepare", "()V");
	jmethodID start = (*env)->GetMethodID(env, cls, "start", "()V");
	if ((err = rup_exception(env, "MediaPlayer methods not found")) != NULL) goto done;

	jobject p = (*env)->NewObject(env, cls, ctor);
	if ((err = rup_exception(env, "MediaPlayer could not be created")) != NULL) goto done;
	jstring js = (*env)->NewStringUTF(env, path);
	(*env)->CallVoidMethod(env, p, setSource, js);
	(*env)->DeleteLocalRef(env, js);
	if ((err = rup_exception(env, "the file could not be opened")) == NULL) {
		(*env)->CallVoidMethod(env, p, prepare);
		if ((err = rup_exception(env, "the audio could not be prepared")) == NULL) {
			jmethodID getDuration = (*env)->GetMethodID(env, cls, "getDuration", "()I");
			*durMs = (*env)->CallIntMethod(env, p, getDuration); // -1 if unknown
			(*env)->ExceptionClear(env);
			(*env)->CallVoidMethod(env, p, start);
			err = rup_exception(env, "the audio could not start");
		}
	}
	if (err == NULL) {
		g_player = (*env)->NewGlobalRef(env, p);
	} else {
		jmethodID release = (*env)->GetMethodID(env, cls, "release", "()V");
		(*env)->CallVoidMethod(env, p, release);
		(*env)->ExceptionClear(env);
	}
	(*env)->DeleteLocalRef(env, p);
	(*env)->DeleteLocalRef(env, cls);
done:
	if (attached) (*vm)->DetachCurrentThread(vm);
	return err;
}

static void rup_stop(uintptr_t vmp) {
	JavaVM* vm = (JavaVM*)vmp;
	int attached;
	JNIEnv* env = rup_env(vm, &attached);
	if (env == NULL) return;
	rup_release(env);
	if (attached) (*vm)->DetachCurrentThread(vm);
}
*/
import "C"

import (
	"errors"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"gioui.org/app"
)

type androidPlayer struct{ mu sync.Mutex }

func newPlatformPlayer() player { return &androidPlayer{} }

func (p *androidPlayer) Play(path string) (time.Duration, <-chan struct{}, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	runtime.LockOSThread() // JNI attach/detach belongs to one OS thread
	defer runtime.UnlockOSThread()
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var dur C.int
	if msg := C.rup_play(C.uintptr_t(app.JavaVM()), cpath, &dur); msg != nil {
		return 0, nil, errors.New(C.GoString(msg))
	}
	// MediaPlayer gives the length; the tracker ends the sound by it.
	return time.Duration(dur) * time.Millisecond, nil, nil
}

func (p *androidPlayer) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	C.rup_stop(C.uintptr_t(app.JavaVM()))
	return nil
}
