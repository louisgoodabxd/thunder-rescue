package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type successEntry struct {
	LoggedTs       int64  `json:"logged_ts"`
	CompletionTime string `json:"completion_time"`
	Hash           string `json:"hash"`
	Name           string `json:"name"`
	TaskID         int64  `json:"task_id"`
	ResourceSize   int64  `json:"resource_size"`
	TotalReceive   int64  `json:"total_receive"`
}

// successLogPath: thunder_rescue_success.jsonl next to the state file.
func successLogPath(cfg *Config) string {
	return filepath.Join(filepath.Dir(cfg.StateFile), "thunder_rescue_success.jsonl")
}

// logNewSuccesses appends one JSONL entry per Thunder task that newly
// reached CompletionTime (backfills historical completions on first run).
// Returns number of new entries. Caller saves state afterwards.
func logNewSuccesses(cfg *Config, st *State, tasks []ThunderTask) (int, error) {
	var fresh []ThunderTask
	for _, t := range tasks {
		if t.CompletionTimeMs <= 0 || t.InfoHash == "" {
			continue
		}
		if _, seen := st.SuccessLogged[lowerHash(t.InfoHash)]; seen {
			continue
		}
		fresh = append(fresh, t)
	}
	if len(fresh) == 0 {
		return 0, nil
	}
	sort.Slice(fresh, func(i, j int) bool { return fresh[i].CompletionTimeMs < fresh[j].CompletionTimeMs })
	path := successLogPath(cfg)
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer fh.Close()
	now := time.Now().Unix()
	enc := json.NewEncoder(fh)
	for _, t := range fresh {
		comp := time.UnixMilli(t.CompletionTimeMs).Format("2006-01-02 15:04:05")
		e := successEntry{
			LoggedTs: now, CompletionTime: comp, Hash: lowerHash(t.InfoHash),
			Name: t.Name, TaskID: t.TaskID, ResourceSize: t.ResourceSize, TotalReceive: t.TotalReceive,
		}
		if err := enc.Encode(e); err != nil {
			return 0, err
		}
		st.SuccessLogged[lowerHash(t.InfoHash)] = now
		fmt.Printf("RESCUE_SUCCESS %s %s size=%d name=%s\n", comp, e.Hash, e.ResourceSize, trunc(t.Name, 60))
	}
	fmt.Printf("RESCUE_SUCCESS_LOG: +%d -> %s\n", len(fresh), path)
	return len(fresh), nil
}
