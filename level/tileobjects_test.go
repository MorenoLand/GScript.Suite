package level

import "testing"

func TestBuiltinTileObjects(t *testing.T) {
	lib, err := BuiltinTileObjects()
	if err != nil {
		t.Fatal(err)
	}
	set, order := lib.Groups, lib.GroupOrder
	want := []string{"Standard", "Castle", "House Inside", "Snow", "Volcano"}
	if len(order) != len(want) {
		t.Fatalf("groups %v want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("groups %v want %v", order, want)
		}
	}
	if names := lib.ObjectOrder["Standard"]; len(names) < 2 || names[0] != "Bush" {
		t.Fatalf("standard object order %v", names)
	}
	bush := set["Standard"]["Bush"]
	if bush == nil || bush.Width != 2 || bush.Height != 2 || len(bush.Tiles) != 2 {
		t.Fatalf("bush %+v", bush)
	}
	if bush.Tiles[0][0] != 2 || bush.Tiles[0][1] != 3 || bush.Tiles[1][0] != 130 || bush.Tiles[1][1] != 131 {
		t.Fatalf("bush tiles %v", bush.Tiles)
	}
	if decodeGOB('f', '/') != -1 {
		t.Fatal("f/ must decode to -1")
	}
	if decodeGOB('A', 'C') != 2 {
		t.Fatal("AC must decode to 2")
	}
}
