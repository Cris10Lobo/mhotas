package msfs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fsuipc = "<?xml version=\"1.0\" encoding=\"Windows-1252\"?>\r\n" +
	"<SimBase.Document Type=\"Launch\" version=\"1,0\">\r\n" +
	"  <Descr>Launch</Descr>\r\n" +
	"  <Launch.Addon>\r\n" +
	"    <Name>FSUIPC7</Name>\r\n" +
	"    <Path>C:\\FSUIPC7\\FSUIPC7.exe</Path>\r\n" +
	"  </Launch.Addon>\r\n" +
	"</SimBase.Document>\r\n"

func TestAddKeepsOtherAddonsAndRemoveRestoresFile(t *testing.T) {
	added, err := addEntry(fsuipc, `C:\Program Files\mHOTAS\mhotas.exe`, "--minimized")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<Name>FSUIPC7</Name>", "<Name>mHOTAS</Name>", `<Path>C:\Program Files\mHOTAS\mhotas.exe</Path>`, "<CommandLine>--minimized</CommandLine>"} {
		if !strings.Contains(added, want) {
			t.Errorf("missing %q in:\n%s", want, added)
		}
	}
	if strings.Contains(strings.ReplaceAll(added, "\r\n", ""), "\n") {
		t.Error("mixed line endings in a CRLF file")
	}
	if got := removeEntry(added); got != fsuipc {
		t.Errorf("remove didn't restore the original:\n%q", got)
	}
}

func TestRemoveLeavesCommentedOutBlocksAlone(t *testing.T) {
	doc := strings.Replace(fsuipc, "  <Launch.Addon>\r\n",
		"  <!-- <Launch.Addon> <Name>mHOTAS</Name> disabled -->\r\n  <Launch.Addon>\r\n", 1)
	added, err := addEntry(doc, `C:\a\mhotas.exe`, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := removeEntry(added); got != doc {
		t.Errorf("comment or file changed:\n%s", got)
	}
}

func TestAddReplacesOldEntry(t *testing.T) {
	once, _ := addEntry(newDoc, `C:\old\mhotas.exe`, "")
	twice, _ := addEntry(once, `C:\new\mhotas.exe`, "")
	if n := strings.Count(twice, "<Name>mHOTAS</Name>"); n != 1 {
		t.Fatalf("%d entries, want 1:\n%s", n, twice)
	}
	if strings.Contains(twice, `C:\old`) {
		t.Error("old path kept")
	}
}

func TestAddEscapesPath(t *testing.T) {
	got, _ := addEntry(newDoc, `C:\R&D\mhotas.exe`, "")
	if !strings.Contains(got, `<Path>C:\R&amp;D\mhotas.exe</Path>`) {
		t.Errorf("path not escaped:\n%s", got)
	}
}

func TestAddWritesNonASCIIAsCharacterReferences(t *testing.T) {
	got, _ := addEntry(newDoc, `C:\Users\Zoé\mhotas.exe`, "")
	if !strings.Contains(got, `<Path>C:\Users\Zo&#233;\mhotas.exe</Path>`) {
		t.Errorf("non-ASCII written raw:\n%s", got)
	}
}

func TestAddRejectsUnclosedDocument(t *testing.T) {
	if _, err := addEntry("<SimBase.Document>", "x.exe", ""); err == nil {
		t.Error("want an error")
	}
}

func TestRegisterBacksUpOnceAndUnregisters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "exe.xml")
	os.WriteFile(path, []byte(fsuipc), 0o644)

	if err := Register(path, `C:\a\mhotas.exe`, ""); err != nil {
		t.Fatal(err)
	}
	if err := Register(path, `C:\b\mhotas.exe`, ""); err != nil {
		t.Fatal(err)
	}
	if !Registered(path) {
		t.Fatal("not registered")
	}
	if bak, _ := os.ReadFile(path + ".mhotas.bak"); string(bak) != fsuipc {
		t.Errorf("backup isn't the untouched original:\n%s", bak)
	}
	if err := Unregister(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != fsuipc || Registered(path) {
		t.Errorf("unregister left:\n%s", got)
	}
}

func TestRegisterCreatesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "exe.xml")
	if err := Register(path, `C:\a\mhotas.exe`, ""); err != nil {
		t.Fatal(err)
	}
	if !Registered(path) {
		t.Fatal("not registered")
	}
	if _, err := os.Stat(path + ".mhotas.bak"); err == nil {
		t.Error("backed up a file that didn't exist")
	}
	if err := Unregister(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("unregister left the file it created")
	}
}
