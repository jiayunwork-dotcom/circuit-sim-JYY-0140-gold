package netlist

import "testing"

func TestParseUnknownElement(t *testing.T) {
	_, err := Parse([]byte("X1 n1 0 5\n"))
	if !IsError(err, ErrUnknownKind) {
		t.Fatalf("expected unknown kind error, got %v", err)
	}
	_, err = Parse([]byte(`{"elements":[{"name":"X1","kind":"X","a":"n1","b":"0","value":5}]}`))
	if !IsError(err, ErrUnknownKind) {
		t.Fatalf("expected unknown kind error for json, got %v", err)
	}
}

func TestParseMissingGround(t *testing.T) {
	nl, err := Parse([]byte("R1 n1 n2 1000\nR2 n2 n3 2000\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(nl); !IsError(err, ErrMissingGround) {
		t.Fatalf("expected missing ground error, got %v", err)
	}
}

func TestParseZeroResistance(t *testing.T) {
	nl, err := Parse([]byte("R1 n1 0 0\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(nl); !IsError(err, ErrZeroValue) {
		t.Fatalf("expected zero value error, got %v", err)
	}
}

func TestParseZeroCapacitance(t *testing.T) {
	nl, err := Parse([]byte("C1 n1 0 0\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(nl); !IsError(err, ErrZeroValue) {
		t.Fatalf("expected zero value error, got %v", err)
	}
}

func TestParseDuplicateName(t *testing.T) {
	nl, err := Parse([]byte("R1 n1 0 1000\nR1 n2 0 2000\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(nl); !IsError(err, ErrDuplicateName) {
		t.Fatalf("expected duplicate name error, got %v", err)
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse([]byte("   \n")); !IsError(err, ErrEmpty) {
		t.Fatalf("expected empty error, got %v", err)
	}
}

func TestParseTextJSONEquivalence(t *testing.T) {
	text := "V1 n1 0 10\nR1 n1 n2 5000\nR2 n2 0 5000\nC1 n2 0 1e-4 ic=0.5\nD1 n2 0 is=1e-12\n"
	jsonData, err := MarshalJSON(mustParse(t, text))
	if err != nil {
		t.Fatal(err)
	}
	fromJSON, err := Parse(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	fromText := mustParse(t, text)
	if len(fromJSON.Elements) != len(fromText.Elements) {
		t.Fatalf("element count differs: json %d text %d", len(fromJSON.Elements), len(fromText.Elements))
	}
	for i := range fromJSON.Elements {
		a, b := fromJSON.Elements[i], fromText.Elements[i]
		if a.Name != b.Name || a.Kind != b.Kind || a.A != b.A || a.B != b.B || a.Value != b.Value {
			t.Fatalf("element %d differs: %+v vs %+v", i, a, b)
		}
	}
}

func mustParse(t *testing.T, data string) *Netlist {
	t.Helper()
	nl, err := Parse([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return nl
}
