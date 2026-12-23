package item_completions

import "testing"

func TestCompletionsWithNames(t *testing.T) {
	svc, _ := newService(t)

	t.Run("заполняет только ru и сохраняет порядок", func(t *testing.T) {
		got, err := svc.CompletionsWithNames("oak", 10)
		if err != nil {
			t.Fatalf("CompletionsWithNames: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("len = %d, ожидается 2", len(got))
		}
		if got[0].ItemID != "minecraft:oak_log" || got[0].ItemName != "Дубовое брёвно" {
			t.Fatalf("got[0] = %+v", got[0])
		}
		if got[1].ItemID != "minecraft:oak_planks" || got[1].ItemName != "" {
			t.Fatalf("got[1] = %+v, ожидается пустое имя без ru", got[1])
		}
	})

	t.Run("без ru имя пустое", func(t *testing.T) {
		got, err := svc.CompletionsWithNames("st", 10)
		if err != nil {
			t.Fatalf("CompletionsWithNames: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("len = %d, ожидается 2", len(got))
		}
		if got[0].ItemID != "minecraft:stick" || got[0].ItemName != "" {
			t.Fatalf("got[0] = %+v", got[0])
		}
		if got[1].ItemID != "minecraft:stone" || got[1].ItemName != "" {
			t.Fatalf("got[1] = %+v", got[1])
		}
	})

	t.Run("пустой результат non-nil", func(t *testing.T) {
		got, err := svc.CompletionsWithNames("zzzz", 10)
		if err != nil {
			t.Fatalf("CompletionsWithNames: %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("got = %#v, ожидается пустой не-nil срез", got)
		}
	})
}
