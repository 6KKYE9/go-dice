package main

import (
	"math/rand"
	"strings"
	"testing"
)

func mustParse(t *testing.T, s string) *Expr {
	t.Helper()
	e, err := Parse(s)
	if err != nil {
		t.Fatalf("解析 %q 失败: %v", s, err)
	}
	return e
}

func TestParseSimple(t *testing.T) {
	e := mustParse(t, "3d6")
	if len(e.Terms) != 1 {
		t.Fatalf("该有 1 项，得到 %d", len(e.Terms))
	}
	tm := e.Terms[0]
	if tm.Count != 3 || tm.Sides != 6 || tm.Sign != 1 {
		t.Errorf("解析不对: %+v", tm)
	}
}

// d20 省略了个数，默认是 1
func TestParseOmitCount(t *testing.T) {
	e := mustParse(t, "d20")
	if e.Terms[0].Count != 1 || e.Terms[0].Sides != 20 {
		t.Errorf("d20 该是 1 个 20 面: %+v", e.Terms[0])
	}
}

func TestParseMultiTerm(t *testing.T) {
	e := mustParse(t, "2d6+1d4+3")
	if len(e.Terms) != 3 {
		t.Fatalf("该有 3 项，得到 %d", len(e.Terms))
	}
	if e.Terms[2].Sides != 0 || e.Terms[2].Fixed != 3 {
		t.Errorf("第三项该是常数 3: %+v", e.Terms[2])
	}
}

func TestParseMinus(t *testing.T) {
	e := mustParse(t, "1d20-2")
	if e.Terms[1].Sign != -1 {
		t.Errorf("第二项该是负号: %+v", e.Terms[1])
	}
	// 减号项的小计得是负的
	r := e.Roll(rand.New(rand.NewSource(1)))
	if r.Terms[1].Subtotal != -2 {
		t.Errorf("减去 2 该得 -2，得到 %d", r.Terms[1].Subtotal)
	}
}

// 表达式开头就是负号
func TestParseLeadingMinus(t *testing.T) {
	e := mustParse(t, "-1d4+10")
	if e.Terms[0].Sign != -1 {
		t.Errorf("首项该是负号: %+v", e.Terms[0])
	}
	r := e.Roll(rand.New(rand.NewSource(1)))
	if r.Total > 9 || r.Total < 6 {
		t.Errorf("结果该在 6~9 之间，得到 %d", r.Total)
	}
}

func TestParseKeepHigh(t *testing.T) {
	e := mustParse(t, "4d6kh3")
	if e.Terms[0].KeepH != 3 {
		t.Errorf("该取最高 3 个: %+v", e.Terms[0])
	}
}

// 光写 kh 不带数字默认取 1
func TestParseKeepDefault(t *testing.T) {
	e := mustParse(t, "2d20kh")
	if e.Terms[0].KeepH != 1 {
		t.Errorf("kh 不带数字该默认 1，得到 %d", e.Terms[0].KeepH)
	}
}

// 大小写和空格都得容忍
func TestParseTolerant(t *testing.T) {
	for _, s := range []string{"3D6", "3 d 6", " 3d6 ", "2D20KH1"} {
		if _, err := Parse(s); err != nil {
			t.Errorf("%q 该能解析: %v", s, err)
		}
	}
}

func TestParseBad(t *testing.T) {
	for _, s := range []string{
		"", "  ", "abc", "d", "3d", "3dx", "xd6",
		"0d6",     // 0 个骰子
		"3d0",     // 0 面
		"-3d6kh0", // 取 0 个
		"1d6+",    // 结尾多个运算符
		"1d6++2",
		"2d6kh1kl1", // kh kl 冲突
	} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q 该报错", s)
		}
	}
}

// 不限制的话 999999d999 会把内存吃光
func TestParseRejectsHuge(t *testing.T) {
	if _, err := Parse("999999d6"); err == nil {
		t.Error("骰子数太多该被拦下")
	}
	if _, err := Parse("1d99999999"); err == nil {
		t.Error("面数太大该被拦下")
	}
}

// 要取的个数超过骰子数，按全取处理而不是越界 panic
func TestKeepMoreThanCount(t *testing.T) {
	e := mustParse(t, "2d6kh5")
	if e.Terms[0].KeepH != 2 {
		t.Errorf("该被压到 2，得到 %d", e.Terms[0].KeepH)
	}
	r := e.Roll(rand.New(rand.NewSource(1)))
	if len(r.Terms[0].Kept) != 2 {
		t.Errorf("该保留 2 个，得到 %d", len(r.Terms[0].Kept))
	}
}

func TestRollInRange(t *testing.T) {
	e := mustParse(t, "3d6")
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 2000; i++ {
		v := e.Roll(r).Total
		if v < 3 || v > 18 {
			t.Fatalf("3d6 结果越界了: %d", v)
		}
	}
}

// 单面骰只能出 1
func TestD1AlwaysOne(t *testing.T) {
	e := mustParse(t, "5d1")
	r := rand.New(rand.NewSource(1))
	if got := e.Roll(r).Total; got != 5 {
		t.Errorf("5d1 该恒等于 5，得到 %d", got)
	}
}

func TestKeepHighPicksLargest(t *testing.T) {
	e := mustParse(t, "4d6kh3")
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 500; i++ {
		res := e.Roll(r)
		tr := res.Terms[0]
		if len(tr.Rolls) != 4 {
			t.Fatalf("该掷 4 个，得到 %d", len(tr.Rolls))
		}
		if len(tr.Kept) != 3 {
			t.Fatalf("该保留 3 个，得到 %d", len(tr.Kept))
		}
		// 被丢掉的那个必须是最小的
		minKept := tr.Kept[0]
		for _, v := range tr.Kept {
			if v < minKept {
				minKept = v
			}
		}
		dropped := sum(tr.Rolls) - sum(tr.Kept)
		if dropped > minKept {
			t.Fatalf("丢掉的 %d 比留下的最小值 %d 还大: %v -> %v", dropped, minKept, tr.Rolls, tr.Kept)
		}
	}
}

func TestKeepLowPicksSmallest(t *testing.T) {
	e := mustParse(t, "3d20kl1")
	r := rand.New(rand.NewSource(3))
	for i := 0; i < 500; i++ {
		tr := e.Roll(r).Terms[0]
		lo := tr.Rolls[0]
		for _, v := range tr.Rolls {
			if v < lo {
				lo = v
			}
		}
		if tr.Kept[0] != lo {
			t.Fatalf("kl1 该取最小的 %d，得到 %d（原始 %v）", lo, tr.Kept[0], tr.Rolls)
		}
	}
}

func sum(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

// pick 不能把原始点数的顺序改掉，不然输出的 Rolls 就不是真实顺序了
func TestPickDoesNotMutate(t *testing.T) {
	rolls := []int{5, 1, 3, 2}
	orig := make([]int, len(rolls))
	copy(orig, rolls)
	pick(rolls, 2, 0)
	for i := range rolls {
		if rolls[i] != orig[i] {
			t.Fatalf("原切片被改了: %v", rolls)
		}
	}
}

// 同一个种子必须出一样的结果
func TestDeterministicSeed(t *testing.T) {
	e := mustParse(t, "5d20+3")
	a := e.Roll(rand.New(rand.NewSource(99))).Total
	b := e.Roll(rand.New(rand.NewSource(99))).Total
	if a != b {
		t.Errorf("同种子结果该一样: %d vs %d", a, b)
	}
}

func TestRange(t *testing.T) {
	e := mustParse(t, "3d6+2")
	lo, hi, mean := e.Range()
	if lo != 5 || hi != 20 {
		t.Errorf("范围该是 5~20，得到 %d~%d", lo, hi)
	}
	if mean != 12.5 {
		t.Errorf("期望该是 12.5，得到 %v", mean)
	}
}

// 带负号的项，范围计算不能搞反
func TestRangeWithMinus(t *testing.T) {
	e := mustParse(t, "1d6-1d4")
	lo, hi, _ := e.Range()
	if lo != 1-4 || hi != 6-1 {
		t.Errorf("范围该是 -3~5，得到 %d~%d", lo, hi)
	}
}

func TestRangeCoversActual(t *testing.T) {
	for _, expr := range []string{"3d6", "2d20kh1+5", "1d8-1d4", "4d6kh3"} {
		e := mustParse(t, expr)
		lo, hi, _ := e.Range()
		r := rand.New(rand.NewSource(11))
		for i := 0; i < 3000; i++ {
			v := e.Roll(r).Total
			if v < lo || v > hi {
				t.Fatalf("%s 掷出 %d，超出理论范围 %d~%d", expr, v, lo, hi)
			}
		}
	}
}

func TestString(t *testing.T) {
	e := mustParse(t, "2d6+3")
	s := e.Roll(rand.New(rand.NewSource(1))).String()
	if !strings.Contains(s, "2d6") || !strings.Contains(s, "=") {
		t.Errorf("输出看着不对: %s", s)
	}
	// 带 kh 的要把丢掉的也显示出来
	s2 := mustParse(t, "4d6kh3").Roll(rand.New(rand.NewSource(1))).String()
	if !strings.Contains(s2, "取") {
		t.Errorf("该显示保留了哪几个: %s", s2)
	}
}
