/*
 * Copyright 2025 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package sequentialthinking

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentToolInvocations(t *testing.T) {
	tool, err := NewTool()
	if err != nil {
		t.Fatal(err)
	}
	const count = 64
	start := make(chan struct{})
	results := make(chan ThoughtResult, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			input, err := json.Marshal(ThoughtRequest{
				Thought: fmt.Sprintf("thought %d", i), ThoughtNumber: i + 1,
				TotalThoughts: count, BranchFromThought: 1, BranchID: fmt.Sprintf("branch-%d", i%4),
			})
			if err != nil {
				t.Error(err)
				return
			}
			raw, err := tool.InvokableRun(context.Background(), string(input))
			if err != nil {
				t.Error(err)
				return
			}
			var result ThoughtResult
			if err := json.Unmarshal([]byte(raw), &result); err != nil {
				t.Error(err)
				return
			}
			results <- result
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	seen := make(map[int]bool, count)
	for result := range results {
		n := result.ThoughtHistoryLength
		if n < 1 || n > count || seen[n] {
			t.Errorf("invalid or duplicate history length: %d", n)
		}
		seen[n] = true
		if n == count && len(result.Branches) != 4 {
			t.Errorf("final branches = %v, want four", result.Branches)
		}
	}
	if len(seen) != count {
		t.Fatalf("received %d distinct history lengths, want %d", len(seen), count)
	}
}
