#include <jni.h>
#include "_cgo_export.h"

JNIEXPORT jboolean JNICALL Java_app_velaroute_mobile_Reality_start(JNIEnv *env,jclass cls,jbyteArray data,jint fd,jstring addr,jstring dns){
    jsize n=(*env)->GetArrayLength(env,data);
    jbyte *buf=(*env)->GetByteArrayElements(env,data,NULL);
    if(!buf)return JNI_FALSE;
    const char *ip=(*env)->GetStringUTFChars(env,addr,NULL);
    const char *server=ip?(*env)->GetStringUTFChars(env,dns,NULL):NULL;
    int ok=server && StartReality((char*)buf,n,fd,(char*)ip,(char*)server);
    if(server)(*env)->ReleaseStringUTFChars(env,dns,server);
    if(ip)(*env)->ReleaseStringUTFChars(env,addr,ip);
    (*env)->ReleaseByteArrayElements(env,data,buf,JNI_ABORT);
    return ok?JNI_TRUE:JNI_FALSE;
}
JNIEXPORT void JNICALL Java_app_velaroute_mobile_Reality_stop(JNIEnv *env,jclass cls){StopReality();}
JNIEXPORT jint JNICALL Java_app_velaroute_mobile_Reality_health(JNIEnv *env,jclass cls){return RealityHealth();}

#include <stdlib.h>
#include <string.h>
JNIEXPORT jbyteArray JNICALL Java_app_velaroute_mobile_Reality_exitInfo(JNIEnv *env,jclass cls){
    char *value=RealityExit();
    if(!value)return NULL;
    jsize n=(jsize)strlen(value);
    jbyteArray bytes=(*env)->NewByteArray(env,n);
    if(bytes)(*env)->SetByteArrayRegion(env,bytes,0,n,(jbyte*)value);
    free(value);
    return bytes;
}
