package asset

// I-V43.P4 的跨仓护栏：本仓的阶段阶梯是 core `internal/champion/stage_gate.go`
// 的**镜像**，不是第二套定义（core 只读，本腿不改它）。core 增删一级、或改了
// 顺序，本仓必须同批跟；没跟就红。
//
// 为什么不是 import：core 的 module path 是单段 `tellurion`，Go 要求首段含点，
// 任何仓都 `require` 不了它。所以唯一可行的「引用」是**源文件级比对**。
//
// core 源不在场时本腿显式 skip（CI 只 checkout 本仓，不跨仓拉源码——见
// AGENTS.md §2）：skip ≠ 通过。本仓侧的冻结期望由 `TestStageLadderFrozen` 兜底，
// 本地/联调有 core 邻接 checkout 时用 `TELLURION_CORE_REPO=<path>` 指定实跑。

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// coreStageLadderRelPath 是 core 侧阶梯定义的位置（唯一真相）。
const coreStageLadderRelPath = "internal/champion/stage_gate.go"

// TestStageLadderMirrorsCore 把本仓镜像与 core 的 `var stageLadder` 逐项比对。
func TestStageLadderMirrorsCore(t *testing.T) {
	path, tried := coreStageLadderFile()
	if path == "" {
		t.Skipf("core 源不在场（试过：%s）：跨仓阶梯比对腿**未执行**（skip ≠ 通过）；"+
			"本地用 TELLURION_CORE_REPO=<core 仓路径> 实跑", strings.Join(tried, ", "))
	}

	want, err := parseStageLadder(path)
	if err != nil {
		t.Fatalf("解析 core 阶梯失败（%s）：%v", path, err)
	}
	if len(want) < 2 {
		t.Fatalf("core 阶梯只解析出 %d 级（%v）：解析可能失效，本腿的「一致」不可信", len(want), want)
	}

	got := StageLadder()
	if len(got) != len(want) {
		t.Fatalf("阶段阶梯与 core 不一致：core 是 %v，本仓镜像 %v（core 是唯一真相，本仓必须跟）", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("阶段阶梯第 %d 级与 core 不一致：core 是 %q，本仓镜像 %q（顺序即规则，不得重排）",
				i, want[i], got[i])
		}
	}
}

// coreStageLadderFile 定位 core 的 `stage_gate.go`，返回路径与尝试过的候选。
//
// 顺序：`TELLURION_CORE_REPO`（显式）→ 仓根旁的 `../tellurion` / `../../tellurion`
// （联调时同名 checkout）。都没有就返回空路径——调用方 skip，不伪造「一致」。
func coreStageLadderFile() (string, []string) {
	tried := make([]string, 0, 3)
	candidates := make([]string, 0, 3)
	if root := strings.TrimSpace(os.Getenv("TELLURION_CORE_REPO")); root != "" {
		candidates = append(candidates, root)
	}
	if repoRoot, err := stageRepoRoot(); err == nil {
		candidates = append(candidates,
			filepath.Join(repoRoot, "..", "tellurion"),
			filepath.Join(repoRoot, "..", "..", "tellurion"),
		)
	}
	for _, root := range candidates {
		path := filepath.Join(root, filepath.FromSlash(coreStageLadderRelPath))
		tried = append(tried, path)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, tried
		}
	}
	return "", tried
}

// stageRepoRoot 返回本仓根：本文件在 <root>/internal/asset/ 下。
func stageRepoRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", os.ErrNotExist
	}
	return filepath.Abs(filepath.Join(filepath.Dir(file), "..", ".."))
}

// parseStageLadder 从 core 源文件里取出 `var stageLadder` 的阶段名（按定义顺序）。
//
// 只用 AST、不执行 core 代码：元素可以是常量标识符（`StageDraft`）或字符串字面量；
// 标识符按同文件的 const 声明解析成字符串，解析不到即报错（不猜、不跳过）。
func parseStageLadder(path string) ([]Stage, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}

	stageNames := make(map[string]string)
	ast.Inspect(file, func(n ast.Node) bool {
		decl, ok := n.(*ast.GenDecl)
		if !ok || decl.Tok != token.CONST {
			return true
		}
		for _, spec := range decl.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range value.Names {
				if i >= len(value.Values) {
					continue
				}
				lit, ok := value.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				if unquoted, unquoteErr := strconv.Unquote(lit.Value); unquoteErr == nil {
					stageNames[name.Name] = unquoted
				}
			}
		}
		return true
	})

	var ladder []Stage
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		decl, ok := n.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR || found {
			return true
		}
		for _, spec := range decl.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range value.Names {
				if name.Name != "stageLadder" || i >= len(value.Values) {
					continue
				}
				lit, ok := value.Values[i].(*ast.CompositeLit)
				if !ok {
					continue
				}
				found = true
				for _, element := range lit.Elts {
					switch typed := element.(type) {
					case *ast.Ident:
						if nameValue, ok := stageNames[typed.Name]; ok {
							ladder = append(ladder, Stage(nameValue))
						} else {
							ladder = append(ladder, Stage(typed.Name))
						}
					case *ast.BasicLit:
						if typed.Kind == token.STRING {
							if unquoted, unquoteErr := strconv.Unquote(typed.Value); unquoteErr == nil {
								ladder = append(ladder, Stage(unquoted))
							}
						}
					}
				}
			}
		}
		return true
	})
	if !found {
		return nil, errors.New("core 源里没有找到 `var stageLadder`（阶梯可能改名 / 换位置）：本腿无法比对，不按通过处理")
	}
	return ladder, nil
}
