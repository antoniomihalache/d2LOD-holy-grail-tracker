// Package d2 isolates the classic item decoder from application models.
package d2

import (
	"fmt"
	"github.com/nokka/d2s"
	"io"
)

type Item struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	GrailID  string `json:"grail_id,omitempty"`
	Socketed []Item `json:"socketed,omitempty"`
}

// ReadList reads exactly count top-level records and their socket children.
// The adapter converts malformed-input panics in the legacy dependency to errors.
func ReadList(r io.ByteReader, count int) (items []Item, err error) {
	defer func() {
		if p := recover(); p != nil {
			items = nil
			err = fmt.Errorf("invalid item structure: %v", p)
		}
	}()
	raw, err := d2s.ParseItemList(r, count)
	if err != nil {
		return nil, err
	}
	for _, v := range raw {
		items = append(items, normalize(v))
	}
	return items, nil
}
func normalize(v d2s.Item) Item {
	i := Item{Code: v.Type, Name: v.TypeName}
	switch {
	case v.GivenRuneword == 1:
		i.GrailID = fmt.Sprintf("runeword:%d", v.RunewordID)
		i.Name = v.RunewordName
	case v.Quality == 7:
		i.GrailID = fmt.Sprintf("unique:%d", v.UniqueID)
		i.Name = v.UniqueName
	case v.Quality == 5:
		i.GrailID = fmt.Sprintf("set:%d", v.SetID)
		i.Name = v.SetName
	case len(v.Type) == 3 && v.Type[0] == 'r' && v.Type[1] >= '0' && v.Type[1] <= '3' && v.Type[2] >= '0' && v.Type[2] <= '9':
		i.GrailID = "rune:" + v.Type
	}
	if i.Name == "" {
		i.Name = i.Code
	}
	for _, s := range v.SocketedItems {
		i.Socketed = append(i.Socketed, normalize(s))
	}
	return i
}
