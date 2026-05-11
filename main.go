package main
import ("fmt";"os";"os/exec";"strings")
func main() {
	repo := "."
	if len(os.Args) > 1 { repo = os.Args[1] }
	fmt.Print("{")
	
	// Total commits
	out, _ := run(repo, "git", "rev-list", "--count", "HEAD")
	commits := strings.TrimSpace(string(out))
	fmt.Printf(`"commits":%s`, commits)
	
	// Total authors
	out, _ = run(repo, "git", "shortlog", "-sn", "HEAD")
	authors := strings.Split(strings.TrimSpace(string(out)), "\n")
	fmt.Printf(`,"authors":%d`, len(authors))
	
	// First commit date
	out, _ = run(repo, "git", "log", "--reverse", "--format=%aI", "HEAD")
	dates := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(dates) > 0 { fmt.Printf(`,"first_commit":"%s"`, dates[0]) }
	if len(dates) > 1 { fmt.Printf(`,"last_commit":"%s"`, dates[len(dates)-1]) }
	
	// Total files
	out, _ = run(repo, "git", "ls-files")
	files := strings.Split(strings.TrimSpace(string(out)), "\n")
	fmt.Printf(`,"files":%d`, len(files))
	
	// Languages
	out, _ = run(repo, "git", "ls-files")
	exts := make(map[string]int)
	for _, f := range files {
		if idx := strings.LastIndex(f, "."); idx >= 0 {
			exts[f[idx:]]++
		}
	}
	fmt.Printf(`,"languages":{`)
	first := true
	for ext, count := range exts {
		if !first { fmt.Print(",") }; first = false
		fmt.Printf(`"%s":%d`, ext, count)
	}
	fmt.Println("}}")
}
func run(dir, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	return cmd.Output()
}
