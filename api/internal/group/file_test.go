package group

import "testing"

func TestFileLimits(t *testing.T) {
	for _, name := range []string{"../a.pdf", "a\\b.jpg", "a\r\n.txt", "秘密\u202etxt.pdf", "run.exe", ".txt", "a.pdf "} {
		if ValidFile(name, 1) {
			t.Fatal(name)
		}
	}
	if !ValidFile("設計 図.PNG", FileLimit) || ValidFile("a.txt", 0) || ValidFile("a.txt", FileLimit+1) {
		t.Fatal("size")
	}
}
