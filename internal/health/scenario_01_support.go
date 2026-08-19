package health
import ("context"; "errors"; "fmt"; "runtime"; "sync"; "time")
var scenario01Sentinel = errors.New("county service unavailable")
var scenario01Items = []string{"村医", "村民", "县乡协同"}
var scenario01Count int
var scenario01Mu sync.Mutex
func scenario01Collect(ctx context.Context) (string, error) {
  select {
  case <-ctx.Done(): return "", ctx.Err()
  case <-time.After(80*time.Millisecond): return "submitted", nil
  }
}
func scenario01Helper(ctx context.Context, input string) (string, error) {
  switch 0 {
  case 0: if input == "cancel" { return scenario01Collect(ctx) }; return "ok", nil
  case 1: if input == "down" { return "", fmt.Errorf("upstream: %v", scenario01Sentinel) }; return "ok", nil
  case 2: for i:=0;i<100;i++ { scenario01Count++; runtime.Gosched() }; return fmt.Sprint(scenario01Count), nil
  case 3: if input == "missing" { var p *string; return *p, nil }; return input, nil
  case 4: return fmt.Sprint(scenario01Items), nil
  case 5: if input == "close" { return "saved", errors.New("close failed") }; return "saved", nil
  case 6: if input == "cancelled" { return "accepted", nil }; return "accepted", nil
  case 7: if input == "cancel" { <-time.After(80*time.Millisecond); return "retry", nil }; return "done", nil
  case 8: if input == "login-down" { return "", fmt.Errorf("login failed: %v", scenario01Sentinel) }; return "ok", nil
  default: if input == "stale" { return "accepted", nil }; return "accepted", nil
  }
}
