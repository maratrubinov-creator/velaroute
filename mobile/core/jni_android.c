#include <jni.h>
#include <stdlib.h>
#include <string.h>
#include "_cgo_export.h"

JNIEXPORT jstring JNICALL Java_app_velaroute_mobile_Bridge_prepare(JNIEnv *env,jclass cls,jbyteArray data,jint mode) {
    jsize n=(*env)->GetArrayLength(env,data);
    jbyte *buf=(*env)->GetByteArrayElements(env,data,NULL);
    if(!buf) return NULL;
    char *result=Prepare((char*)buf,n,mode);
    (*env)->ReleaseByteArrayElements(env,data,buf,JNI_ABORT);
    if(!result) return NULL;
    jstring value=(*env)->NewStringUTF(env,result);
    free(result);
    return value;
}
JNIEXPORT jbyteArray JNICALL Java_app_velaroute_mobile_Bridge_exitInfo(JNIEnv *env,jclass cls){
    char *result=ExitInfo();
    if(!result)return NULL;
    jsize n=(jsize)strlen(result);
    jbyteArray value=(*env)->NewByteArray(env,n);
    if(value)(*env)->SetByteArrayRegion(env,value,0,n,(const jbyte*)result);
    free(result);
    return value;
}
JNIEXPORT jboolean JNICALL Java_app_velaroute_mobile_Bridge_connect(JNIEnv *env,jclass cls,jint fd) {
    return Connect(fd) ? JNI_TRUE : JNI_FALSE;
}

JNIEXPORT void JNICALL Java_app_velaroute_mobile_Bridge_disconnect(JNIEnv *env,jclass cls) {
    Disconnect();
}
JNIEXPORT jint JNICALL Java_app_velaroute_mobile_Bridge_health(JNIEnv *env,jclass cls) {
    return Health();
}

JNIEXPORT void JNICALL Java_app_velaroute_mobile_Bridge_beginAttempt(JNIEnv *env,jclass cls){BeginAttempt();}
JNIEXPORT void JNICALL Java_app_velaroute_mobile_Bridge_cancelAttempt(JNIEnv *env,jclass cls){CancelAttempt();}
