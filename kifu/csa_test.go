package kifu

import (
	"reflect"
	"strings"
	"testing"
)

const hirate = "lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL b - 1"

// 初期局面からの数手。筋は 10-筋 ではなく USI の数字のまま、段は a..i になること。
func TestDecodeCSA(t *testing.T) {
	got, end, err := DecodeCSA(hirate, []string{"+2726FU", "-8384FU", "+7776FU"})
	if err != nil || end != "" {
		t.Fatalf("DecodeCSA = %v, %q, %v", got, end, err)
	}
	want := []string{"2g2f", "8c8d", "7g7f"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DecodeCSA = %v, want %v", got, want)
	}
}

// ⚠️ CSA は移動後の駒種を書く。**同じ "UM" でも、角が成った手と馬が動いた手がある。**
// 前者だけに "+" が付くこと。
func TestDecodeCSAPromotion(t *testing.T) {
	moves := []string{
		"+7776FU", "-3334FU",
		"+8822UM", // 角が成って 2二 の角を取る → "+" が付く
		"-3142GI",
		"+2211UM", // 既に馬 → "+" は付かない
	}
	got, _, err := DecodeCSA(hirate, moves)
	if err != nil {
		t.Fatalf("DecodeCSA: %v (got %v)", err, got)
	}
	want := []string{"7g7f", "3c3d", "8h2b+", "3a4b", "2b1a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DecodeCSA = %v, want %v", got, want)
	}
}

// 角交換（この確認のために作った手順）。
// 後手の "-2277UM" は成り、先手の "+8877GI" はただの取り返し。
func TestDecodeCSAKakugawari(t *testing.T) {
	moves := strings.Fields("+7776FU -3334FU +8877KA -1314FU +7988GI -2277UM +8877GI -9394FU")
	got, _, err := DecodeCSA(hirate, moves)
	if err != nil {
		t.Fatalf("DecodeCSA: %v", err)
	}
	if got[5] != "2b7g+" || got[6] != "8h7g" {
		t.Errorf("6,7手目 = %q, %q, want \"2b7g+\", \"8h7g\"", got[5], got[6])
	}

	// 日本語表記まで通す（kicho はこの経路で KIF を作る）。
	texts, err := FormatMoves(hirate, got)
	if err != nil {
		t.Fatalf("FormatMoves: %v", err)
	}
	names := make([]string, len(texts))
	for i, m := range texts {
		names[i] = m.Text
	}
	want := []string{
		"▲７六歩", "△３四歩", "▲７七角", "△１四歩",
		"▲８八銀", "△７七角成", "▲同　銀", "△９四歩",
	}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("FormatMoves =\n%v\nwant\n%v", names, want)
	}
}

func TestDecodeCSADrop(t *testing.T) {
	start := "4k4/9/9/9/9/9/9/9/4K4 b N 1"
	got, _, err := DecodeCSA(start, []string{"+0044KE"})
	if err != nil || !reflect.DeepEqual(got, []string{"N*4d"}) {
		t.Errorf("DecodeCSA = %v, %v, want [N*4d]", got, err)
	}
}

// 終局表記はそこで止め、KIF の終局の名前を返す。後ろに何かあっても読まない。
func TestDecodeCSATerminal(t *testing.T) {
	got, end, err := DecodeCSA(hirate, []string{"+7776FU", "T3", "", "-3334FU", "%TORYO", "+8822UM"})
	if err != nil {
		t.Fatalf("DecodeCSA: %v", err)
	}
	if end != "投了" || !reflect.DeepEqual(got, []string{"7g7f", "3c3d"}) {
		t.Errorf("DecodeCSA = %v, %q, want [7g7f 3c3d], \"投了\"", got, end)
	}
	if _, ok := TerminalMarker(end); !ok {
		t.Errorf("%q が TerminalMarkers にありません", end)
	}
}

// 写し先がすべて TerminalMarkers にあること（KIF に書いたときに終局として読まれるため）。
func TestCSASpecialsAreTerminalMarkers(t *testing.T) {
	for csa, name := range csaSpecials {
		if _, ok := TerminalMarker(name); !ok {
			t.Errorf("%s → %q が TerminalMarkers にありません", csa, name)
		}
	}
}

// ⚠️ 知らない % は黙って読み飛ばさない（終局した棋譜が対局中に見える）。
func TestDecodeCSAUnknownSpecial(t *testing.T) {
	got, end, err := DecodeCSA(hirate, []string{"+7776FU", "%+ILLEGAL_ACTION"})
	if err == nil {
		t.Fatalf("DecodeCSA = %v, %q, want error", got, end)
	}
	if !reflect.DeepEqual(got, []string{"7g7f"}) {
		t.Errorf("エラーでもそこまでの手を返すこと: got %v", got)
	}
}

// ⚠️ 1 手抜けた棋譜を黙って通さない。エラーでもそこまでの手は返す。
func TestDecodeCSATurnMismatch(t *testing.T) {
	got, _, err := DecodeCSA(hirate, []string{"+7776FU", "+2726FU"})
	if err == nil || !strings.Contains(err.Error(), "2手目") {
		t.Fatalf("err = %v, want 2手目の手番エラー", err)
	}
	if !reflect.DeepEqual(got, []string{"7g7f"}) {
		t.Errorf("got %v, want [7g7f]", got)
	}

	// 後手番から始まる局面（駒落ち）では "-" が先。
	start, _ := StartSFEN("香落ち")
	if _, _, err := DecodeCSA(start, []string{"+7776FU"}); err == nil {
		t.Error("後手番の局面で + を受けた")
	}
}

func TestDecodeCSAInvalid(t *testing.T) {
	for _, s := range []string{
		"+7776F",  // 短い
		"7776FU+", // 符号が無い
		"+7776XX", // 知らない駒
		"+7076FU", // 移動元の段が 0
		"+7770FU", // 移動先が盤の外
		"+5576FU", // 移動元が空
		"+7776KY", // 移動元の駒と合わない
		"+0055TO", // 成駒は打てない
		"+0055OU", // 玉は打てない
	} {
		if got, _, err := DecodeCSA(hirate, []string{s}); err == nil {
			t.Errorf("DecodeCSA(%q) = %v, want error", s, got)
		}
	}
}

// 1 局（145 手 + %TORYO）を最後まで読めること。
//
// 手順は乱数で選んだ合法手（架空の対局）。両者の成り・持ち駒の打ち・成駒の移動・「同」・「打」・「直」が入るものを選んである。
// ⚠️ **実際の対局の棋譜をテストに置かないこと**（再配布になる）。
func TestDecodeCSAFullGame(t *testing.T) {
	moves := strings.Fields(`+1918KY -6162KI +7776FU -8384FU +5948OU -6252KI +7968GI -5354FU +6879GI -8283HI +8833UM -2233KA +8977KE -3377KA
+7978GI -7786UM +6766FU -8676UM +7889GI -0035FU +3736FU -3536FU +4746FU -3132GI +6958KI -3637TO +4837OU -0047KE
+3748OU -4739NK +4859OU -0078KA +4939KI -0036GI +0037FU -3637NG +2937KE -7845UM +0031GI -7658UM +2858HI -0044KI
+3142NG -4142KI +8786FU -4589UM +3948KI -2324FU +5968OU -2133KE +0079KA -4241KI +8685FU -8945UM +8584FU -4578UM
+6878OU -7182GI +4849KI -4434KI +8483TO -0068GI +0056KA -6857GI +6665FU -4344FU +5634KA -5758NG +7887OU -0053GI
+8798OU -5849NG +9889OU -0067HI +0042KI -5342GI +3452UM -4152KI +0075KE -6797RY +7563NK -9799RY +8999OU -0045KY
+8382TO -0015KI +0039GI -0012KA +6352NK -5152OU +6564FU -0062FU +6463FU -4939NG +0058KI -0022GI +7988KA -3243GI
+3725KE -2425FU +6362TO -5262OU +8291TO -5455FU +5848KI -0078KI +0035FU -0072KE +0029KY -0064FU +0067KI -7888KI
+9988OU -0071KE +8887OU -2223GI +4838KI -4251GI +9181TO -4546KY +6777KI -4649NY +0042HI -6263OU +8786OU -1526KI
+7766KI -2332GI +4232RY -0077KA +8675OU -1278UM +3243RY -6362OU +4373RY -6261OU +0098FU -7788UM +0019HI -7887UM
+6667KI -2636KI +0085KI -3635KI +0076KE %TORYO`)
	got, end, err := DecodeCSA(hirate, moves)
	if err != nil {
		t.Fatalf("DecodeCSA: %v (%d手まで)", err, len(got))
	}
	if len(got) != 145 || end != "投了" {
		t.Fatalf("got %d手, %q, want 145手, \"投了\"", len(got), end)
	}
	texts, err := FormatMoves(hirate, got)
	if err != nil {
		t.Fatalf("FormatMoves: %v", err)
	}
	for i, m := range texts {
		if !m.OK {
			t.Errorf("%d手目 %q を日本語表記にできません", i+1, m.USI)
		}
	}
	if last := texts[144].Text; last != "▲７六桂打" {
		t.Errorf("145手目 = %q, want \"▲７六桂打\"", last)
	}
}
