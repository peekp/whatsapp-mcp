package main

import (
	"reflect"
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestApplyMentions(t *testing.T) {
	lid := types.NewJID("100000000000001", types.HiddenUserServer)
	pn := types.NewJID("31600000002", types.DefaultUserServer)
	text, jids, err := applyMentions("Hoi @31600000001 en @31600000002",
		[]mentionPair{{"31600000001", lid}, {"31600000002", pn}})
	if err != nil {
		t.Fatal(err)
	}
	if text != "Hoi @100000000000001 en @31600000002" {
		t.Fatalf("text %q", text)
	}
	want := []string{"100000000000001@lid", "31600000002@s.whatsapp.net"}
	if !reflect.DeepEqual(jids, want) {
		t.Fatalf("jids %v", jids)
	}
	if _, _, err := applyMentions("no token here", []mentionPair{{"31600000001", lid}}); err == nil {
		t.Fatal("a mention missing from the text must be refused")
	}
}
