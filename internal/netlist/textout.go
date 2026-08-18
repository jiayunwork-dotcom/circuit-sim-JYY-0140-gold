package netlist

import (
	"fmt"
	"strconv"
	"strings"
)

func ToText(nl *Netlist) []byte {
	var b strings.Builder
	for _, el := range nl.Elements {
		b.WriteString(el.Name)
		b.WriteString(" ")
		b.WriteString(el.A)
		b.WriteString(" ")
		b.WriteString(el.B)
		b.WriteString(" ")
		b.WriteString(strconv.FormatFloat(el.Value, 'g', -1, 64))
		if el.IC != 0 {
			b.WriteString(" ic=")
			b.WriteString(strconv.FormatFloat(el.IC, 'g', -1, 64))
		}
		if el.IL0 != 0 {
			b.WriteString(" il0=")
			b.WriteString(strconv.FormatFloat(el.IL0, 'g', -1, 64))
		}
		if el.IS != 0 {
			b.WriteString(" is=")
			b.WriteString(strconv.FormatFloat(el.IS, 'g', -1, 64))
		}
		if el.VT != 0 {
			b.WriteString(" vt=")
			b.WriteString(strconv.FormatFloat(el.VT, 'g', -1, 64))
		}
		b.WriteString("\n")
	}
	return []byte(b.String())
}

func FormatValue(v float64) string {
	return fmt.Sprintf("%g", v)
}
