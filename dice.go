package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

// 一组骰子，比如 3d6kh2 表示掷 3 个 6 面骰取最高的 2 个
type Term struct {
	Count int
	Sides int
	KeepH int // 取最高的几个，0 表示不限
	KeepL int
	Sign  int // +1 或 -1
	Fixed int // 常数项，Sides 为 0 时用这个
}

type Expr struct {
	Raw   string
	Terms []Term
}

type TermRoll struct {
	Term
	Rolls    []int // 原始点数
	Kept     []int // 实际计入的
	Subtotal int
}

type Roll struct {
	Expr  string
	Terms []TermRoll
	Total int
}

var (
	ErrEmptyExpr = errors.New("表达式是空的")
	maxDice      = 10000
	maxSides     = 1000000
)

func Parse(s string) (*Expr, error) {
	raw := strings.TrimSpace(s)
	if raw == "" {
		return nil, ErrEmptyExpr
	}
	clean := strings.ToLower(strings.ReplaceAll(raw, " ", ""))

	e := &Expr{Raw: raw}
	sign := 1
	i := 0
	// 开头就是 + 或 - 的话先吃掉
	if clean[0] == '+' || clean[0] == '-' {
		if clean[0] == '-' {
			sign = -1
		}
		i = 1
	}

	for i < len(clean) {
		// 找到下一个 + 或 -，中间那段就是一个项
		j := i
		for j < len(clean) && clean[j] != '+' && clean[j] != '-' {
			j++
		}
		part := clean[i:j]
		if part == "" {
			return nil, fmt.Errorf("表达式里有空的项: %s", raw)
		}
		t, err := parseTerm(part)
		if err != nil {
			return nil, err
		}
		t.Sign = sign
		e.Terms = append(e.Terms, t)

		if j >= len(clean) {
			break
		}
		if clean[j] == '-' {
			sign = -1
		} else {
			sign = 1
		}
		i = j + 1
		// 结尾是个孤零零的运算符
		if i >= len(clean) {
			return nil, fmt.Errorf("表达式结尾多了个运算符: %s", raw)
		}
	}

	if len(e.Terms) == 0 {
		return nil, ErrEmptyExpr
	}
	return e, nil
}

func parseTerm(s string) (Term, error) {
	var t Term

	// 纯数字就是常数项
	if !strings.Contains(s, "d") {
		n, err := strconv.Atoi(s)
		if err != nil {
			return t, fmt.Errorf("看不懂的项: %s", s)
		}
		t.Fixed = n
		return t, nil
	}

	// 先切出 kh / kl 后缀
	body := s
	for _, kw := range []string{"kh", "kl"} {
		if idx := strings.Index(body, kw); idx >= 0 {
			numStr := body[idx+2:]
			n := 1 // 光写 kh 不写数字默认取 1 个
			if numStr != "" {
				var err error
				n, err = strconv.Atoi(numStr)
				if err != nil {
					return t, fmt.Errorf("%s 后面要跟数字: %s", kw, s)
				}
			}
			if n < 1 {
				return t, fmt.Errorf("%s 要取的个数至少是 1: %s", kw, s)
			}
			if kw == "kh" {
				t.KeepH = n
			} else {
				t.KeepL = n
			}
			body = body[:idx]
		}
	}
	if t.KeepH > 0 && t.KeepL > 0 {
		return t, fmt.Errorf("kh 和 kl 不能同时用: %s", s)
	}

	di := strings.Index(body, "d")
	countStr, sidesStr := body[:di], body[di+1:]

	t.Count = 1
	if countStr != "" {
		n, err := strconv.Atoi(countStr)
		if err != nil {
			return t, fmt.Errorf("骰子个数不是数字: %s", s)
		}
		t.Count = n
	}
	if sidesStr == "" {
		return t, fmt.Errorf("d 后面要跟面数: %s", s)
	}
	n, err := strconv.Atoi(sidesStr)
	if err != nil {
		return t, fmt.Errorf("面数不是数字: %s", s)
	}
	t.Sides = n

	if t.Count < 1 {
		return t, fmt.Errorf("骰子个数至少是 1: %s", s)
	}
	if t.Sides < 1 {
		return t, fmt.Errorf("面数至少是 1: %s", s)
	}
	// 不限制的话 999999d999 会直接把内存吃光
	if t.Count > maxDice {
		return t, fmt.Errorf("骰子最多 %d 个: %s", maxDice, s)
	}
	if t.Sides > maxSides {
		return t, fmt.Errorf("面数最多 %d: %s", maxSides, s)
	}
	// 取的个数比骰子还多，就是全取
	if t.KeepH > t.Count {
		t.KeepH = t.Count
	}
	if t.KeepL > t.Count {
		t.KeepL = t.Count
	}
	return t, nil
}

func (e *Expr) Roll(r *rand.Rand) Roll {
	out := Roll{Expr: e.Raw}
	for _, t := range e.Terms {
		tr := TermRoll{Term: t}

		if t.Sides == 0 {
			tr.Subtotal = t.Fixed * t.Sign
			out.Terms = append(out.Terms, tr)
			out.Total += tr.Subtotal
			continue
		}

		tr.Rolls = make([]int, t.Count)
		for i := range tr.Rolls {
			tr.Rolls[i] = r.Intn(t.Sides) + 1
		}

		tr.Kept = pick(tr.Rolls, t.KeepH, t.KeepL)
		sum := 0
		for _, v := range tr.Kept {
			sum += v
		}
		tr.Subtotal = sum * t.Sign
		out.Terms = append(out.Terms, tr)
		out.Total += tr.Subtotal
	}
	return out
}

// 挑出要计入的那些点数，不改原切片
func pick(rolls []int, keepH, keepL int) []int {
	if keepH <= 0 && keepL <= 0 {
		out := make([]int, len(rolls))
		copy(out, rolls)
		return out
	}
	sorted := make([]int, len(rolls))
	copy(sorted, rolls)
	sort.Ints(sorted)

	if keepH > 0 {
		return sorted[len(sorted)-keepH:]
	}
	return sorted[:keepL]
}

// 理论上的最小值、最大值、期望
func (e *Expr) Range() (min, max int, mean float64) {
	for _, t := range e.Terms {
		if t.Sides == 0 {
			min += t.Fixed * t.Sign
			max += t.Fixed * t.Sign
			mean += float64(t.Fixed * t.Sign)
			continue
		}

		n := t.Count
		if t.KeepH > 0 {
			n = t.KeepH
		} else if t.KeepL > 0 {
			n = t.KeepL
		}

		lo, hi := n*1, n*t.Sides
		// 单个骰子的期望是 (1+面数)/2。带 kh/kl 时这不准，只是个粗估
		avg := float64(n) * float64(1+t.Sides) / 2

		if t.Sign < 0 {
			min -= hi
			max -= lo
			mean -= avg
		} else {
			min += lo
			max += hi
			mean += avg
		}
	}
	return
}

func (r Roll) String() string {
	var sb strings.Builder
	for i, t := range r.Terms {
		if i > 0 {
			if t.Sign < 0 {
				sb.WriteString(" - ")
			} else {
				sb.WriteString(" + ")
			}
		} else if t.Sign < 0 {
			sb.WriteString("-")
		}

		if t.Sides == 0 {
			fmt.Fprintf(&sb, "%d", t.Fixed)
			continue
		}
		fmt.Fprintf(&sb, "%dd%d", t.Count, t.Sides)
		if t.KeepH > 0 {
			fmt.Fprintf(&sb, "kh%d", t.KeepH)
		}
		if t.KeepL > 0 {
			fmt.Fprintf(&sb, "kl%d", t.KeepL)
		}
		sb.WriteString(fmtInts(t.Rolls))
		if len(t.Kept) != len(t.Rolls) {
			sb.WriteString("取" + fmtInts(t.Kept))
		}
	}
	fmt.Fprintf(&sb, " = %d", r.Total)
	return sb.String()
}

func fmtInts(xs []int) string {
	ss := make([]string, len(xs))
	for i, x := range xs {
		ss[i] = strconv.Itoa(x)
	}
	return "[" + strings.Join(ss, ",") + "]"
}
