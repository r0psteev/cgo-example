package main

// The preamble below (multiline comment)
// must be directly above the "import C"
// with no blank lines in between, and the duo
// should appear before any code.
// ie putting another import statement above them
// will cause error (I got this answer from chatgpt)
// i wonder how to reference prompts answers from chatgpt.

/*
#include <stdlib.h>
#include "functions.h"
*/
import "C"
import "unsafe"


func main() {
	//C.SayHello("Arnold");
	msg := C.CString("Fooobar 123\n");
	defer C.free(unsafe.Pointer(msg));
	C.SayHello(msg);
}
