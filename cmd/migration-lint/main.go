package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	TimestampPattern = `^\d{14}_`
	LegacyPattern    = `^\d+_`
	UpSuffix         = ".up.sql"
	DownSuffix       = ".down.sql"
	RiskAcceptedTag  = "MIGRATION_RISK_ACCEPTED"
)

type MigrationFile struct {
	Name     string
	Version  string
	BaseName string
	IsUp     bool
	Path     string
	IsLegacy bool
}

type Issue struct {
	Severity string
	Message  string
	File     string
}

type LintResult struct {
	Issues []Issue
	Passed bool
}

type RiskRule struct {
	Pattern        string
	ExcludePattern string
	Description    string
	Severity       string
	CheckType      string
	RequiresTag    bool
	TagName        string
}

var highRiskRules = []RiskRule{
	{
		Pattern:     `(?i)\bDROP\s+TABLE\s+`,
		Description: "DROP TABLE 是高风险操作，会永久删除表及其数据。如需执行，请添加注释：-- MIGRATION_RISK_ACCEPTED: DROP_TABLE",
		Severity:    "ERROR",
		CheckType:   "up",
		RequiresTag: true,
		TagName:     "DROP_TABLE",
		ExcludePattern: `(?i)\bDROP\s+TABLE\s+IF\s+EXISTS\s+`,
	},
	{
		Pattern:     `(?i)\bALTER\s+TABLE\s+\w+\s+DROP\s+COLUMN\s+`,
		Description: "DROP COLUMN 是高风险操作，会永久删除列数据。如需执行，请添加注释：-- MIGRATION_RISK_ACCEPTED: DROP_COLUMN",
		Severity:    "ERROR",
		CheckType:   "up",
		RequiresTag: true,
		TagName:     "DROP_COLUMN",
		ExcludePattern: `(?i)\bALTER\s+TABLE\s+\w+\s+DROP\s+COLUMN\s+IF\s+EXISTS\s+`,
	},
	{
		Pattern:     `(?i)\bTRUNCATE\s+TABLE\b`,
		Description: "TRUNCATE 是高风险操作，会立即清空表数据。如需执行，请添加注释：-- MIGRATION_RISK_ACCEPTED: TRUNCATE",
		Severity:    "ERROR",
		CheckType:   "all",
		RequiresTag: true,
		TagName:     "TRUNCATE",
	},
	{
		Pattern:     `(?i)\bALTER\s+TABLE\s+\w+\s+ADD\s+COLUMN\s+\w+\s+.*NOT\s+NULL\s+DEFAULT\s+`,
		Description: "直接添加 NOT NULL DEFAULT 可能破坏历史数据。建议使用三步策略：1) ADD COLUMN (nullable), 2) UPDATE existing rows, 3) SET NOT NULL。如需继续，请添加注释：-- MIGRATION_RISK_ACCEPTED: NOT_NULL_DEFAULT",
		Severity:    "ERROR",
		CheckType:   "up",
		RequiresTag: true,
		TagName:     "NOT_NULL_DEFAULT",
	},
}

var warningRules = []RiskRule{
	{
		Pattern:     `(?i)\bALTER\s+TABLE\s+\w+\s+ALTER\s+COLUMN\s+\w+\s+TYPE\b`,
		Description: "修改列类型可能导致数据截断或转换错误",
		Severity:    "WARNING",
		CheckType:   "up",
		RequiresTag: false,
	},
	{
		Pattern:     `(?i)\bCREATE\s+INDEX\b.*\bCONCURRENTLY\b`,
		Description: "CREATE INDEX CONCURRENTLY 需要特殊处理，不能在事务中运行",
		Severity:    "WARNING",
		CheckType:   "up",
		RequiresTag: false,
	},
}

var infoRules = []RiskRule{
	{
		Pattern:     `(?i)\bALTER\s+TABLE\s+\w+\s+ALTER\s+COLUMN\s+\w+\s+SET\s+DEFAULT\s+`,
		Description: "设置默认值只影响未来插入的行，不会修改现有数据",
		Severity:    "INFO",
		CheckType:   "up",
		RequiresTag: false,
	},
}

func main() {
	migrationsDir := flag.String("dir", "./migrations", "Migrations directory path")
	checkGit := flag.Bool("git-check", true, "Check if migration files are tracked in git")
	strictMode := flag.Bool("strict", true, "Strict mode: warnings become errors")
	flag.Parse()

	result := runLint(*migrationsDir, *checkGit, *strictMode)

	for _, issue := range result.Issues {
		printIssue(issue)
	}

	if result.Passed {
		fmt.Println("\n✅ All migration checks passed!")
		os.Exit(0)
	} else {
		fmt.Printf("\n❌ Migration checks failed with %d issues\n", len(result.Issues))
		os.Exit(1)
	}
}

func runLint(dir string, checkGit bool, strictMode bool) LintResult {
	var result LintResult
	result.Passed = true

	absDir, err := filepath.Abs(dir)
	if err != nil {
		result.Issues = append(result.Issues, Issue{
			Severity: "ERROR",
			Message:  fmt.Sprintf("Failed to get absolute path: %v", err),
			File:     dir,
		})
		result.Passed = false
		return result
	}

	if _, err := os.Stat(absDir); os.IsNotExist(err) {
		result.Issues = append(result.Issues, Issue{
			Severity: "ERROR",
			Message:  fmt.Sprintf("Migrations directory not found: %s", absDir),
			File:     dir,
		})
		result.Passed = false
		return result
	}

	files, err := os.ReadDir(absDir)
	if err != nil {
		result.Issues = append(result.Issues, Issue{
			Severity: "ERROR",
			Message:  fmt.Sprintf("Failed to read migrations directory: %v", err),
			File:     dir,
		})
		result.Passed = false
		return result
	}

	var migrations []MigrationFile
	timestampRegex := regexp.MustCompile(TimestampPattern)
	legacyRegex := regexp.MustCompile(LegacyPattern)

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		name := f.Name()
		fullPath := filepath.Join(absDir, name)

		isUp := strings.HasSuffix(name, UpSuffix)
		isDown := strings.HasSuffix(name, DownSuffix)

		if !isUp && !isDown {
			continue
		}

		baseName := strings.TrimSuffix(strings.TrimSuffix(name, UpSuffix), DownSuffix)
		var version string
		var isLegacy bool

		if timestampRegex.MatchString(name) {
			version = baseName[:14]
			isLegacy = false
		} else if legacyRegex.MatchString(name) {
			parts := strings.SplitN(baseName, "_", 2)
			version = parts[0]
			isLegacy = true
		} else {
			result.Issues = append(result.Issues, Issue{
				Severity: "ERROR",
				Message:  "Invalid migration file name format. Expected: YYYYMMDDHHMMSS_description.{up,down}.sql (new format) or N_description.{up,down}.sql (legacy format)",
				File:     fullPath,
			})
			result.Passed = false
			continue
		}

		migrations = append(migrations, MigrationFile{
			Name:     name,
			Version:  version,
			BaseName: baseName,
			IsUp:     isUp,
			Path:     fullPath,
			IsLegacy: isLegacy,
		})
	}

	if len(migrations) == 0 {
		result.Issues = append(result.Issues, Issue{
			Severity: "WARNING",
			Message:  "No migration files found",
			File:     dir,
		})
		return result
	}

	checkPairs(&result, migrations)
	checkVersions(&result, migrations)
	checkDuplicates(&result, migrations)
	checkContent(&result, migrations)

	if checkGit {
		checkGitTracking(&result, migrations, absDir)
	}

	if strictMode {
		for i := range result.Issues {
			if result.Issues[i].Severity == "WARNING" {
				result.Issues[i].Severity = "ERROR"
				result.Passed = false
			}
		}
	} else {
		hasErrors := false
		for _, issue := range result.Issues {
			if issue.Severity == "ERROR" {
				hasErrors = true
				break
			}
		}
		result.Passed = !hasErrors
	}

	return result
}

func checkPairs(result *LintResult, migrations []MigrationFile) {
	baseNames := make(map[string][]MigrationFile)

	for _, m := range migrations {
		baseNames[m.BaseName] = append(baseNames[m.BaseName], m)
	}

	for baseName, files := range baseNames {
		hasUp := false
		hasDown := false

		for _, f := range files {
			if f.IsUp {
				hasUp = true
			} else {
				hasDown = true
			}
		}

		if !hasUp {
			result.Issues = append(result.Issues, Issue{
				Severity: "ERROR",
				Message:  "Missing .up.sql file for migration",
				File:     baseName + ".down.sql",
			})
			result.Passed = false
		}

		if !hasDown {
			result.Issues = append(result.Issues, Issue{
				Severity: "ERROR",
				Message:  "Missing .down.sql file for migration",
				File:     baseName + ".up.sql",
			})
			result.Passed = false
		}
	}
}

func checkVersions(result *LintResult, migrations []MigrationFile) {
	versions := make(map[string]bool)
	var versionList []string

	for _, m := range migrations {
		if !versions[m.Version] {
			versions[m.Version] = true
			versionList = append(versionList, m.Version)
		}
	}

	sort.Strings(versionList)

	for i, v := range versionList {
		num, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			result.Issues = append(result.Issues, Issue{
				Severity: "ERROR",
				Message:  fmt.Sprintf("Invalid version number: %s", v),
				File:     v,
			})
			result.Passed = false
			continue
		}

		if num <= 0 {
			result.Issues = append(result.Issues, Issue{
				Severity: "ERROR",
				Message:  "Version number must be positive",
				File:     v,
			})
			result.Passed = false
		}

		if i > 0 {
			prev, _ := strconv.ParseInt(versionList[i-1], 10, 64)
			if num <= prev {
				result.Issues = append(result.Issues, Issue{
					Severity: "WARNING",
					Message:  fmt.Sprintf("Version %s is not greater than previous version %s", v, versionList[i-1]),
					File:     v,
				})
			}
		}
	}
}

func checkDuplicates(result *LintResult, migrations []MigrationFile) {
	versionCount := make(map[string]int)

	for _, m := range migrations {
		versionCount[m.Version]++
	}

	for version, count := range versionCount {
		if count > 2 {
			result.Issues = append(result.Issues, Issue{
				Severity: "ERROR",
				Message:  fmt.Sprintf("Found duplicate migration version: %s (expected 2 files, found %d)", version, count),
				File:     version,
			})
			result.Passed = false
		}
	}
}

func checkContent(result *LintResult, migrations []MigrationFile) {
	for _, m := range migrations {
		content, err := os.ReadFile(m.Path)
		if err != nil {
			result.Issues = append(result.Issues, Issue{
				Severity: "ERROR",
				Message:  fmt.Sprintf("Failed to read file: %v", err),
				File:     m.Path,
			})
			result.Passed = false
			continue
		}

		contentStr := string(content)

		acceptedRisks := extractAcceptedRisks(contentStr)

		for _, rule := range highRiskRules {
			if !shouldApplyRule(rule.CheckType, m.IsUp) {
				continue
			}

			matched, _ := regexp.MatchString(rule.Pattern, contentStr)
			if matched {
				if rule.ExcludePattern != "" {
					excluded, _ := regexp.MatchString(rule.ExcludePattern, contentStr)
					if excluded {
						continue
					}
				}

				if rule.RequiresTag && acceptedRisks[rule.TagName] {
					continue
				}

				result.Issues = append(result.Issues, Issue{
					Severity: rule.Severity,
					Message:  rule.Description,
					File:     m.Path,
				})
				result.Passed = false
			}
		}

		for _, rule := range warningRules {
			if !shouldApplyRule(rule.CheckType, m.IsUp) {
				continue
			}

			matched, _ := regexp.MatchString(rule.Pattern, contentStr)
			if matched {
				result.Issues = append(result.Issues, Issue{
					Severity: rule.Severity,
					Message:  rule.Description,
					File:     m.Path,
				})
			}
		}

		for _, rule := range infoRules {
			if !shouldApplyRule(rule.CheckType, m.IsUp) {
				continue
			}

			matched, _ := regexp.MatchString(rule.Pattern, contentStr)
			if matched {
				result.Issues = append(result.Issues, Issue{
					Severity: rule.Severity,
					Message:  rule.Description,
					File:     m.Path,
				})
			}
		}

		if m.IsUp {
			checkSafeDefaultValues(result, contentStr, m.Path)
		}
	}
}

func extractAcceptedRisks(content string) map[string]bool {
	accepted := make(map[string]bool)
	lines := strings.Split(content, "\n")

	pattern := regexp.MustCompile(`--\s*` + RiskAcceptedTag + `:\s*(\w+)`)

	for _, line := range lines {
		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 2 {
			riskType := strings.ToUpper(strings.TrimSpace(matches[1]))
			accepted[riskType] = true
		}
	}

	return accepted
}

func shouldApplyRule(checkType string, isUp bool) bool {
	switch checkType {
	case "up":
		return isUp
	case "down":
		return !isUp
	case "all":
		return true
	default:
		return true
	}
}

func checkSafeDefaultValues(result *LintResult, content string, filePath string) {
	hasAddColumnNotNull := regexp.MustCompile(`(?i)ALTER\s+TABLE\s+\w+\s+ADD\s+COLUMN\s+\w+\s+.*NOT\s+NULL`).MatchString(content)
	hasUpdateBefore := regexp.MustCompile(`(?i)UPDATE\s+\w+.*SET\s+.*WHERE.*IS\s+NULL`).MatchString(content)

	if hasAddColumnNotNull && !hasUpdateBefore {
		result.Issues = append(result.Issues, Issue{
			Severity: "WARNING",
			Message:  "Adding NOT NULL column without first updating existing rows. Please use: 1) ADD COLUMN (nullable), 2) UPDATE existing rows, 3) SET NOT NULL",
			File:     filePath,
		})
	}
}

func checkGitTracking(result *LintResult, migrations []MigrationFile, dir string) {
	gitCmd := exec.Command("git", "ls-files", "--others", "--exclude-standard", dir)
	gitOut, err := gitCmd.Output()
	if err != nil {
		result.Issues = append(result.Issues, Issue{
			Severity: "WARNING",
			Message:  fmt.Sprintf("Failed to check git status: %v", err),
			File:     dir,
		})
		return
	}

	untracked := strings.TrimSpace(string(gitOut))
	if untracked == "" {
		return
	}

	untrackedFiles := strings.Split(untracked, "\n")
	for _, uf := range untrackedFiles {
		uf = strings.TrimSpace(uf)
		if uf == "" {
			continue
		}

		for _, m := range migrations {
			absUf, _ := filepath.Abs(uf)
			if absUf == m.Path || strings.HasSuffix(m.Path, uf) {
				result.Issues = append(result.Issues, Issue{
					Severity: "ERROR",
					Message:  "Migration file is not tracked in git. All migrations must be committed to version control.",
					File:     m.Path,
				})
				result.Passed = false
			}
		}
	}
}

func printIssue(issue Issue) {
	var prefix string
	switch issue.Severity {
	case "ERROR":
		prefix = "❌ [ERROR]"
	case "WARNING":
		prefix = "⚠️  [WARNING]"
	default:
		prefix = "ℹ️  [INFO]"
	}

	fmt.Printf("%s\n  File: %s\n  Message: %s\n\n", prefix, issue.File, issue.Message)
}
