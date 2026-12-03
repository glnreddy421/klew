//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>
#include <dlfcn.h>
#include <stdlib.h>

// Security.framework exports these (macOS 10.12+) but the SDK ships no
// header, so look them up at run time as Sparkle does.
typedef Boolean (*isTranslocatedFn)(CFURLRef, bool *, CFErrorRef *);
typedef CFURLRef (*originalPathFn)(CFURLRef, CFErrorRef *);

// klewOriginalPath returns the on-disk app that macOS runs from a temporary
// (translocated) location, or NULL. The caller frees the result.
static char *klewOriginalPath(const char *path) {
	@autoreleasepool {
		void *sec = dlopen("/System/Library/Frameworks/Security.framework/Security", RTLD_LAZY);
		if (sec == NULL) {
			return NULL;
		}
		isTranslocatedFn isTranslocated = (isTranslocatedFn)dlsym(sec, "SecTranslocateIsTranslocatedURL");
		originalPathFn originalPath = (originalPathFn)dlsym(sec, "SecTranslocateCreateOriginalPathForURL");
		if (isTranslocated == NULL || originalPath == NULL) {
			return NULL;
		}
		NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
		bool translocated = false;
		if (!isTranslocated((__bridge CFURLRef)url, &translocated, NULL) || !translocated) {
			return NULL;
		}
		CFURLRef orig = originalPath((__bridge CFURLRef)url, NULL);
		if (orig == NULL) {
			return NULL;
		}
		NSString *p = [(__bridge NSURL *)orig path];
		char *out = p ? strdup([p fileSystemRepresentation]) : NULL;
		CFRelease(orig);
		return out;
	}
}

// klewTrash moves path to the Trash; it returns NULL or an error the caller frees.
static char *klewTrash(const char *path) {
	@autoreleasepool {
		NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
		NSError *err = nil;
		if ([[NSFileManager defaultManager] trashItemAtURL:url resultingItemURL:nil error:&err]) {
			return NULL;
		}
		return strdup(err ? [[err localizedDescription] UTF8String] : "could not move it to the Trash");
	}
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// originalAppPath returns the copy on disk of a translocated app, or "".
func originalAppPath(path string) string {
	cs := C.CString(path)
	defer C.free(unsafe.Pointer(cs))
	out := C.klewOriginalPath(cs)
	if out == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(out))
	return C.GoString(out)
}

// moveToTrash moves path to the Trash, so it can still be restored.
func moveToTrash(path string) error {
	cs := C.CString(path)
	defer C.free(unsafe.Pointer(cs))
	if msg := C.klewTrash(cs); msg != nil {
		defer C.free(unsafe.Pointer(msg))
		return errors.New(C.GoString(msg))
	}
	return nil
}
