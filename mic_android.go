//go:build android

package rup

// माइक on Android, through JNI (layer 3):
//
//   - RECORD_AUDIO is a "dangerous" permission: declaring it (the
//     microphone import below makes gogio add it to the manifest) is not
//     enough. The user must allow it in a system dialog, which we open
//     with Activity.requestPermissions. The Activity is the Context of the
//     View that Gio hands us in app.AndroidViewEvent.
//   - We don't get the dialog's answer (GioActivity doesn't pass
//     onRequestPermissionsResult on), so the app simply asks again: the
//     next सुरु checks the permission once more.
//   - Recording uses android.media.AudioRecord: raw 16-bit mono PCM at
//     44.1 kHz (every phone supports it), which mic.go writes as WAV and
//     measures for the level meter. MediaRecorder's Ogg/Opus was tried
//     first: the voice-clone API rejected those files.

/*
#include <jni.h>
#include <stdint.h>
#include <stdlib.h>

static jobject g_record = NULL; // android.media.AudioRecord
static jbyteArray g_buf = NULL; // Java buffer the samples are read into
static int g_bufLen = 0;

static const char* mic_exception(JNIEnv* env, const char* what) {
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionDescribe(env);
		(*env)->ExceptionClear(env);
		return what;
	}
	return NULL;
}

static JNIEnv* mic_env(JavaVM* vm, int* attached) {
	JNIEnv* env = NULL;
	*attached = 0;
	if ((*vm)->GetEnv(vm, (void**)&env, JNI_VERSION_1_6) == JNI_OK) return env;
	if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) return NULL;
	*attached = 1;
	return env;
}

#define PERM "android.permission.RECORD_AUDIO"

// mic_permission: 1 granted, 0 not granted (and asked for now), -1 error.
static int mic_permission(JNIEnv* env, jobject view) {
	jclass viewCls = (*env)->GetObjectClass(env, view);
	jmethodID getContext = (*env)->GetMethodID(env, viewCls, "getContext", "()Landroid/content/Context;");
	jobject ctx = (*env)->CallObjectMethod(env, view, getContext);
	(*env)->DeleteLocalRef(env, viewCls);
	if (mic_exception(env, "getContext") || ctx == NULL) return -1;

	jclass ctxCls = (*env)->GetObjectClass(env, ctx);
	jmethodID check = (*env)->GetMethodID(env, ctxCls, "checkSelfPermission", "(Ljava/lang/String;)I");
	jstring perm = (*env)->NewStringUTF(env, PERM);
	jint granted = (*env)->CallIntMethod(env, ctx, check, perm);
	if (mic_exception(env, "checkSelfPermission")) { granted = -1; }
	int result = 1;
	if (granted != 0) { // PERMISSION_GRANTED is 0
		jclass strCls = (*env)->FindClass(env, "java/lang/String");
		jobjectArray arr = (*env)->NewObjectArray(env, 1, strCls, perm);
		jmethodID req = (*env)->GetMethodID(env, ctxCls, "requestPermissions", "([Ljava/lang/String;I)V");
		if (req != NULL) {
			(*env)->CallVoidMethod(env, ctx, req, arr, (jint)7301);
		}
		mic_exception(env, "requestPermissions");
		(*env)->DeleteLocalRef(env, arr);
		(*env)->DeleteLocalRef(env, strCls);
		result = 0;
	}
	(*env)->DeleteLocalRef(env, perm);
	(*env)->DeleteLocalRef(env, ctxCls);
	(*env)->DeleteLocalRef(env, ctx);
	return result;
}

static void mic_release(JNIEnv* env) {
	if (g_record != NULL) {
		jclass cls = (*env)->GetObjectClass(env, g_record);
		jmethodID stop = (*env)->GetMethodID(env, cls, "stop", "()V");
		jmethodID release = (*env)->GetMethodID(env, cls, "release", "()V");
		(*env)->CallVoidMethod(env, g_record, stop);
		(*env)->ExceptionClear(env);
		(*env)->CallVoidMethod(env, g_record, release);
		(*env)->ExceptionClear(env);
		(*env)->DeleteLocalRef(env, cls);
		(*env)->DeleteGlobalRef(env, g_record);
		g_record = NULL;
	}
	if (g_buf != NULL) {
		(*env)->DeleteGlobalRef(env, g_buf);
		g_buf = NULL;
	}
}

// mic_open: NULL on success, "PERMISSION" if the user was asked, else an error.
static const char* mic_open(uintptr_t vmp, uintptr_t view, int rate) {
	JavaVM* vm = (JavaVM*)vmp;
	int attached;
	JNIEnv* env = mic_env(vm, &attached);
	if (env == NULL) return "JNI: thread attach failed";
	const char* err = NULL;
	if (view == 0) { err = "NOVIEW"; goto done; }
	int perm = mic_permission(env, (jobject)view);
	if (perm == 0) { err = "PERMISSION"; goto done; }
	if (perm < 0) { err = "the permission could not be checked"; goto done; }
	mic_release(env);

	jclass cls = (*env)->FindClass(env, "android/media/AudioRecord");
	if ((err = mic_exception(env, "AudioRecord class not found")) != NULL || cls == NULL) goto done;
	// CHANNEL_IN_MONO = 16, ENCODING_PCM_16BIT = 2, AudioSource.MIC = 1
	jmethodID minBuf = (*env)->GetStaticMethodID(env, cls, "getMinBufferSize", "(III)I");
	jint size = (*env)->CallStaticIntMethod(env, cls, minBuf, (jint)rate, (jint)16, (jint)2);
	if ((err = mic_exception(env, "getMinBufferSize")) != NULL) goto out;
	if (size <= 0) { err = "this phone can't record at 44.1 kHz"; goto out; }
	if (size < 8192) size = 8192;
	jmethodID ctor = (*env)->GetMethodID(env, cls, "<init>", "(IIIII)V");
	jobject r = (*env)->NewObject(env, cls, ctor, (jint)1, (jint)rate, (jint)16, (jint)2, size * 2);
	if ((err = mic_exception(env, "AudioRecord could not be created")) != NULL) goto out;
	jmethodID getState = (*env)->GetMethodID(env, cls, "getState", "()I");
	if ((*env)->CallIntMethod(env, r, getState) != 1) { // STATE_INITIALIZED
		err = "the microphone is busy or unavailable";
		jmethodID release = (*env)->GetMethodID(env, cls, "release", "()V");
		(*env)->CallVoidMethod(env, r, release);
		(*env)->ExceptionClear(env);
		(*env)->DeleteLocalRef(env, r);
		goto out;
	}
	jmethodID start = (*env)->GetMethodID(env, cls, "startRecording", "()V");
	(*env)->CallVoidMethod(env, r, start);
	if ((err = mic_exception(env, "recording could not start")) != NULL) {
		(*env)->DeleteLocalRef(env, r);
		goto out;
	}
	g_record = (*env)->NewGlobalRef(env, r);
	(*env)->DeleteLocalRef(env, r);
	jbyteArray buf = (*env)->NewByteArray(env, 4096);
	g_buf = (jbyteArray)(*env)->NewGlobalRef(env, buf);
	g_bufLen = 4096;
	(*env)->DeleteLocalRef(env, buf);
out:
	(*env)->DeleteLocalRef(env, cls);
done:
	if (attached) (*vm)->DetachCurrentThread(vm);
	return err;
}

// mic_attach attaches the calling (reading) thread; returns its JNIEnv.
static uintptr_t mic_attach(uintptr_t vmp) {
	JavaVM* vm = (JavaVM*)vmp;
	JNIEnv* env = NULL;
	if ((*vm)->AttachCurrentThread(vm, &env, NULL) != JNI_OK) return 0;
	return (uintptr_t)env;
}

static void mic_detach(uintptr_t vmp) {
	JavaVM* vm = (JavaVM*)vmp;
	(*vm)->DetachCurrentThread(vm);
}

// mic_read blocks until samples arrive; copies up to n bytes into out.
static int mic_read(uintptr_t envp, void* out, int n) {
	JNIEnv* env = (JNIEnv*)envp;
	if (g_record == NULL || g_buf == NULL) return -1;
	if (n > g_bufLen) n = g_bufLen;
	jclass cls = (*env)->GetObjectClass(env, g_record);
	jmethodID read = (*env)->GetMethodID(env, cls, "read", "([BII)I");
	jint got = (*env)->CallIntMethod(env, g_record, read, g_buf, (jint)0, (jint)n);
	(*env)->DeleteLocalRef(env, cls);
	if (mic_exception(env, "read") != NULL || got < 0) return -1;
	(*env)->GetByteArrayRegion(env, g_buf, 0, got, (jbyte*)out);
	return got;
}

static void mic_close(uintptr_t envp) {
	mic_release((JNIEnv*)envp);
}
*/
import "C"

import (
	"errors"
	"runtime"
	"sync"
	"unsafe"

	"gioui.org/app"
	_ "gioui.org/app/permission/microphone" // RECORD_AUDIO in the manifest
	"gioui.org/io/event"
)

// The Android View backing the window, from the latest AndroidViewEvent.
// Gio keeps it valid until the next such event, which arrives on the same
// (रत्न) goroutine that uses it.
var (
	viewMu      sync.Mutex
	androidView uintptr
)

func platformViewEvent(e event.Event) {
	if v, ok := e.(app.AndroidViewEvent); ok {
		viewMu.Lock()
		androidView = v.View
		viewMu.Unlock()
	}
}

// audioRecordSource reads raw PCM from android.media.AudioRecord.
type audioRecordSource struct {
	env C.uintptr_t // the reading thread's JNIEnv
}

func newPlatformSource() pcmSource { return &audioRecordSource{} }

func (s *audioRecordSource) open() (bool, string) {
	viewMu.Lock()
	view := androidView
	viewMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	msg := C.mic_open(C.uintptr_t(app.JavaVM()), C.uintptr_t(view), C.int(sampleRate))
	if msg == nil {
		return true, ""
	}
	switch m := C.GoString(msg); m {
	case "PERMISSION":
		return false, "माइक प्रयोग गर्न अनुमति चाहिन्छ। आएको सन्देशमा 'Allow' थिच्नुहोस्, अनि फेरि रेकर्ड थिच्नुहोस्।"
	case "NOVIEW":
		return false, "एपको झ्याल अझै तयार छैन। फेरि थिच्नुहोस्।"
	default:
		return false, "रेकर्ड सुरु भएन: " + m
	}
}

// beginThread pins the reading goroutine to one OS thread and attaches it
// to the JVM; close detaches it. The goroutine stays locked until it ends.
func (s *audioRecordSource) beginThread() {
	runtime.LockOSThread()
	s.env = C.mic_attach(C.uintptr_t(app.JavaVM()))
}

func (s *audioRecordSource) read(buf []byte) (int, error) {
	if s.env == 0 {
		return 0, errors.New("JNI attach failed")
	}
	n := C.mic_read(s.env, unsafe.Pointer(&buf[0]), C.int(len(buf)))
	if n < 0 {
		return 0, errors.New("microphone read failed")
	}
	return int(n), nil
}

func (s *audioRecordSource) close() {
	if s.env != 0 {
		C.mic_close(s.env)
		C.mic_detach(C.uintptr_t(app.JavaVM()))
		s.env = 0
	}
}
