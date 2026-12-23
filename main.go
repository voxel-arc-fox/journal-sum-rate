package main
import ("bufio"; "encoding/json"; "os"; "strings")
func main() {
	counts := map[string]int{}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) > 0 { counts[fields[0]]++ }
	}
	_ = json.NewEncoder(os.Stdout).Encode(counts)
}