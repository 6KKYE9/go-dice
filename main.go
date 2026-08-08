package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"
)

// reorderArgs 把 flag 挪到位置参数前面，这样写 "go-dice 3d6 -n 6" 也能用。
// Go 的 flag 包默认遇到第一个非 flag 就停止解析，所以这里手动重排一下。
func reorderArgs(args []string) []string {
	boolFlags := map[string]bool{"-q": true, "--q": true}
	var flags, pos []string
	i := 0
	for i < len(args) {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if !boolFlags[a] && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i += 2
				continue
			}
			i++
		} else {
			pos = append(pos, a)
			i++
		}
	}
	return append(flags, pos...)
}

func main() {
	os.Args = append([]string{os.Args[0]}, reorderArgs(os.Args[1:])...)
	n := flag.Int("n", 1, "掷几次")
	seed := flag.Int64("seed", 0, "随机种子，0 表示用当前时间")
	quiet := flag.Bool("q", false, "只输出总点数，方便脚本用")
	stat := flag.Int("stat", 0, "模拟这么多次看分布，比如 -stat 10000")

	flag.Usage = func() {
		fmt.Fprint(os.Stderr, `go-dice - 骰子表达式

  go-dice 3d6
  go-dice "2d20kh1+5"     掷两个 d20 取高的那个再加 5（优势检定）
  go-dice "4d6kh3" -n 6   跑 6 次，经典的属性生成
  go-dice 3d6 -stat 10000 模拟一万次看分布

表达式语法:
  NdM      掷 N 个 M 面骰，N 省略就是 1
  khX      只取最高的 X 个
  klX      只取最低的 X 个
  + -      多项相加减，也能直接写常数

参数:
`)
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	e, err := Parse(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "出错:", err)
		os.Exit(1)
	}

	s := *seed
	if s == 0 {
		s = time.Now().UnixNano()
	}
	r := rand.New(rand.NewSource(s))

	if *stat > 0 {
		runStat(e, r, *stat)
		return
	}

	if *n < 1 {
		fmt.Fprintln(os.Stderr, "出错: 次数至少是 1")
		os.Exit(1)
	}

	total := 0
	for i := 0; i < *n; i++ {
		res := e.Roll(r)
		total += res.Total
		if *quiet {
			fmt.Println(res.Total)
		} else {
			fmt.Println(res)
		}
	}
	if *n > 1 && !*quiet {
		fmt.Printf("\n%d 次合计 %d，平均 %.2f\n", *n, total, float64(total)/float64(*n))
	}
}

func runStat(e *Expr, r *rand.Rand, times int) {
	if times > 10_000_000 {
		fmt.Fprintln(os.Stderr, "出错: 模拟次数太多了，最多一千万")
		os.Exit(1)
	}

	counts := map[int]int{}
	sum := 0
	lo, hi := 0, 0
	for i := 0; i < times; i++ {
		v := e.Roll(r).Total
		counts[v]++
		sum += v
		if i == 0 || v < lo {
			lo = v
		}
		if i == 0 || v > hi {
			hi = v
		}
	}

	keys := make([]int, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	maxC := 0
	for _, c := range counts {
		if c > maxC {
			maxC = c
		}
	}

	tmin, tmax, tmean := e.Range()
	fmt.Printf("%s  模拟 %d 次\n", e.Raw, times)
	fmt.Printf("理论范围 %d ~ %d，理论期望 %.2f\n", tmin, tmax, tmean)
	fmt.Printf("实际范围 %d ~ %d，实际平均 %.4f\n\n", lo, hi, float64(sum)/float64(times))

	for _, k := range keys {
		c := counts[k]
		bar := c * 40 / maxC
		if bar == 0 {
			bar = 1
		}
		fmt.Printf("%4d │%-40s %.2f%%\n", k, strings.Repeat("█", bar), float64(c)/float64(times)*100)
	}
}
