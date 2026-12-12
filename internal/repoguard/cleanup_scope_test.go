package repoguard

// A2（tellurion-docs:docs/reviews/2026-12-10/backend-test-validity-audit-remediation-plan.md）：
// 测试里不许无范围清表。
//
// 本仓库侧用例共享本仓独占的 `strategy` schema（CI 以 `-p 1` 串行，DSN 指向
// `tellurion_strategy_test`），但「记得写 WHERE」不能靠人。core 侧同名腿在
// tellurion/internal/repoguard/test_db_cleanup_scope_test.go。
//
// 判据（AST 只看**字符串字面量**，注释与标识符不算）：
//   - `DELETE FROM` 而同一字面量里没有 `WHERE` → 红；
//   - `TRUNCATE` / `DROP TABLE` / `DISABLE TRIGGER` → 红。
//
// 豁免按「文件 + 类别 + 理由」登记，不许整文件豁免。

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type cleanupExemption struct {
	delete         bool
	truncate       bool
	dropTable      bool
	disableTrigger bool
	reason         string
}

var unscopedCleanupExemptions = map[string]cleanupExemption{
	"internal/registry/pgstore_test.go": {
		delete: true,
		reason: "夹具清 `strategy.frozen_champions` / `strategy.strategy_definition_aggregates`：两张表由本包独占写入，" +
			"套件在 CI 里 `-p 1` 串行、DSN 指向 `tellurion_strategy_test`；用例要断言「登记后只有本用例的行」，" +
			"收窄删除无法表达该前置。复核条件：若跨包并行或共享开发库，改成按 definition_hash 收窄。",
	},
	"internal/asset/pgstore_test.go": {
		truncate: true,
		reason: "`TRUNCATE strategy.strategy_definitions CASCADE`：该表由本包独占，CASCADE 会连带清掉本包的版本 / 制品行；" +
			"套件 `-p 1` + `*_test` 库。复核条件同上。",
	},
	"internal/asset/g1_pg_test.go": {
		delete: true,
		reason: "`strategy_promotions` 是 append-only 且无外键，CASCADE truncate 清不到它，只能按本用例写入的行清空；" +
			"表由本包独占、套件串行。",
	},
	"internal/lifecycle/pgstore_test.go": {
		delete: true,
		reason: "`DELETE FROM strategy.lifecycle_transitions`：本包是该表唯一写者（注释已写明「只清本包唯一写的表」），" +
			"表内容随用例重建，收窄删除无法表达「从空账开始」。",
	},
	"internal/model/pgstore_test.go": {
		truncate: true,
		reason: "夹具按表名逐个 `TRUNCATE` 四张模型账 + `lifecycle_transitions`：这些表由本包与 lifecycle 包共用写入，" +
			"套件 `-p 1` 串行、`*_test` 库；用例要求四张账为空后重新播种。",
	},
	"internal/model/guard_test.go": {
		delete:   true,
		truncate: true,
		reason: "护栏自身的禁用词表（`destructiveTokens` 里的 `\"DELETE FROM\"` / `\"TRUNCATE\"`），" +
			"用来断言生产代码里不出现这些形态，语句从不执行。",
	},
	"internal/lifecycle/guard_test.go": {
		truncate: true,
		reason:   "护栏自身的方法名清单（`destructiveMethodNames` 含 `\"Truncate\"`），不是 SQL，从不执行。",
	},
	"internal/asset/g2_test.go": {
		truncate: true,
		reason: "只读 SQL 判别器的正则字面量（`...|truncate\\s+table)...`）：这里出现 truncate 一词" +
			"正是为了证明写语句会被识别，语句从不执行。",
	},
}

var (
	reDeleteFrom     = regexp.MustCompile(`(?is)\bdelete\s+from\b`)
	reWhere          = regexp.MustCompile(`(?is)\bwhere\b`)
	reTruncate       = regexp.MustCompile(`(?i)\btruncate\b`)
	reDropTable      = regexp.MustCompile(`(?is)\bdrop\s+table\b`)
	reDisableTrigger = regexp.MustCompile(`(?is)\bdisable\s+trigger\b`)
)

func TestTestFilesDoNotWipeTablesWithoutScope(t *testing.T) {
	t.Parallel()

	root := cleanupRepoRoot(t)
	fset := token.NewFileSet()

	var (
		scanned       int
		scopedDeletes int
		offenders     []string
	)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".workbuddy-ai", "node_modules", "vendor", "testdata", "repoguard":
				return fs.SkipDir
			}
			if strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		scanned++
		ex := unscopedCleanupExemptions[rel]

		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, unqErr := strconv.Unquote(lit.Value)
			if unqErr != nil {
				return true
			}
			line := fset.Position(lit.Pos()).Line
			add := func(kind string) {
				offenders = append(offenders, rel+":"+strconv.Itoa(line)+"  "+kind)
			}

			if reDeleteFrom.MatchString(s) {
				if reWhere.MatchString(s) {
					scopedDeletes++
				} else if !ex.delete {
					add("无 WHERE 的 DELETE FROM")
				}
			}
			if reTruncate.MatchString(s) && !ex.truncate {
				add("TRUNCATE")
			}
			if reDropTable.MatchString(s) && !ex.dropTable {
				add("DROP TABLE")
			}
			if reDisableTrigger.MatchString(s) && !ex.disableTrigger {
				add("DISABLE TRIGGER")
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历测试文件失败: %v", err)
	}

	if len(offenders) > 0 {
		t.Fatalf("这些测试里出现了无范围清表（A2：清场只能删本测试创建的数据）：\n%s\n"+
			"改法：DELETE 补 WHERE（按 id / hash / 名等本用例写入的标识收窄）；"+
			"确需豁免须在 unscopedCleanupExemptions 里按类别登记理由，不许整文件豁免。",
			strings.Join(offenders, "\n"))
	}

	if scanned < 30 {
		t.Fatalf("只扫到 %d 个测试文件（期望 >= 30）—— 扫描根可能走偏，本护栏的「零 offender」不可信", scanned)
	}
	if scopedDeletes < 1 {
		t.Fatalf("只识别出 %d 条带 WHERE 的 DELETE FROM 字面量（期望 >= 1）—— 判据可能失效", scopedDeletes)
	}
	t.Logf("无范围清表守卫：扫描 %d 个测试文件，识别 %d 条带 WHERE 的 DELETE", scanned, scopedDeletes)
}

// cleanupRepoRoot 返回仓根：本文件在 <root>/internal/repoguard/ 下。
func cleanupRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller 失败，无法定位仓根")
	}
	root, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", ".."))
	if err != nil {
		t.Fatalf("解析仓根失败: %v", err)
	}
	return root
}
