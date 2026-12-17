package mcp

import (
	"fmt"
	"strings"
)

// Problem represents a technical interview coding problem and its grading rubric.
type Problem struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Difficulty  string            `json:"difficulty"`
	Role        string            `json:"role"`
	Description string            `json:"description"`
	Examples    []string          `json:"examples"`
	Rubric      []string          `json:"rubric"`
	StarterCode map[string]string `json:"starter_code"`
}

// ProblemSummary is a lightweight listing view of a Problem.
type ProblemSummary struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Difficulty string `json:"difficulty"`
	Role       string `json:"role"`
}

// ProblemBank provides access to coding interview problems.
type ProblemBank interface {
	List(difficulty, role string) []ProblemSummary
	Get(id string) (*Problem, error)
}

// InMemoryProblemBank is a built-in starter bank of backend interview problems.
type InMemoryProblemBank struct {
	problems map[string]Problem
	order    []string
}

// DefaultProblemBank returns curated Go/backend coding interview problems.
func DefaultProblemBank() *InMemoryProblemBank {
	items := []Problem{
		{
			ID:          "two-sum",
			Title:       "Two Sum",
			Difficulty:  "easy",
			Role:        "backend",
			Description: "Given an array of integers nums and an integer target, return the indices of the two numbers such that they add up to target. Assume exactly one solution exists and you may not use the same element twice.",
			Examples: []string{
				"Input: nums = [2, 7, 11, 15], target = 9 -> Output: [0, 1]",
				"Input: nums = [3, 2, 4], target = 6 -> Output: [1, 2]",
			},
			Rubric: []string{
				"O(n) time complexity using a hash map",
				"Handles duplicate values without reusing the same index",
				"Clean, idiomatic code with clear edge-case handling",
			},
			StarterCode: map[string]string{
				"go":     "package main\n\nimport \"fmt\"\n\nfunc twoSum(nums []int, target int) []int {\n\t// TODO: implement\n\treturn nil\n}\n\nfunc main() {\n\tfmt.Println(twoSum([]int{2, 7, 11, 15}, 9))\n}\n",
				"python": "def two_sum(nums: list[int], target: int) -> list[int]:\n    # TODO: implement\n    return []\n\nif __name__ == '__main__':\n    print(two_sum([2, 7, 11, 15], 9))\n",
			},
		},
		{
			ID:          "token-bucket",
			Title:       "Token Bucket Rate Limiter",
			Difficulty:  "medium",
			Role:        "go-backend",
			Description: "Implement a thread-safe Token Bucket rate limiter with a given capacity and refill rate (tokens per second). Support an Allow() bool method that consumes 1 token if available.",
			Examples: []string{
				"Capacity=2, Refill=1/s: first two Allow() calls return true, immediate third returns false; after 1s, Allow() returns true.",
			},
			Rubric: []string{
				"Thread safety (sync.Mutex or atomic operations)",
				"Accurate fractional token refill capped at capacity",
				"No background goroutine leak (lazy refill on Allow)",
			},
			StarterCode: map[string]string{
				"go":     "package main\n\nimport (\n\t\"fmt\"\n\t\"time\"\n)\n\ntype RateLimiter struct {\n\t// TODO: add fields\n}\n\nfunc NewRateLimiter(capacity int, refillPerSec float64) *RateLimiter {\n\treturn &RateLimiter{}\n}\n\nfunc (r *RateLimiter) Allow(now time.Time) bool {\n\t// TODO: implement\n\treturn false\n}\n\nfunc main() {\n\tl := NewRateLimiter(2, 1)\n\tnow := time.Now()\n\tfmt.Println(l.Allow(now), l.Allow(now), l.Allow(now))\n}\n",
				"python": "import time\n\nclass RateLimiter:\n    def __init__(self, capacity: int, refill_per_sec: float):\n        # TODO: implement\n        pass\n\n    def allow(self, now: float | None = None) -> bool:\n        # TODO: implement\n        return False\n\nif __name__ == '__main__':\n    lim = RateLimiter(2, 1.0)\n    t = time.monotonic()\n    print(lim.allow(t), lim.allow(t), lim.allow(t))\n",
			},
		},
		{
			ID:          "lru-cache",
			Title:       "LRU Cache",
			Difficulty:  "medium",
			Role:        "backend",
			Description: "Design a Least Recently Used (LRU) cache with fixed capacity supporting O(1) Get(key) and Put(key, value) operations.",
			Examples: []string{
				"Capacity=2: Put(1,1), Put(2,2), Get(1)->1, Put(3,3) evicts key 2, Get(2)->-1",
			},
			Rubric: []string{
				"O(1) average time for both Get and Put",
				"Proper doubly-linked list + hash map (or OrderedDict) eviction",
				"Updating an existing key refreshes recency without growing size",
			},
			StarterCode: map[string]string{
				"go":     "package main\n\nimport \"fmt\"\n\ntype LRUCache struct{}\n\nfunc NewLRUCache(capacity int) *LRUCache { return &LRUCache{} }\nfunc (c *LRUCache) Get(key int) int      { return -1 }\nfunc (c *LRUCache) Put(key, value int)   {}\n\nfunc main() {\n\tc := NewLRUCache(2)\n\tc.Put(1, 1)\n\tfmt.Println(c.Get(1))\n}\n",
				"python": "class LRUCache:\n    def __init__(self, capacity: int):\n        pass\n\n    def get(self, key: int) -> int:\n        return -1\n\n    def put(self, key: int, value: int) -> None:\n        pass\n\nif __name__ == '__main__':\n    c = LRUCache(2)\n    c.put(1, 1)\n    print(c.get(1))\n",
			},
		},
	}

	b := &InMemoryProblemBank{
		problems: make(map[string]Problem, len(items)),
		order:    make([]string, 0, len(items)),
	}
	for _, p := range items {
		b.problems[p.ID] = p
		b.order = append(b.order, p.ID)
	}
	return b
}

// List returns problems filtered by optional difficulty and role (case-insensitive).
func (b *InMemoryProblemBank) List(difficulty, role string) []ProblemSummary {
	diff := strings.ToLower(strings.TrimSpace(difficulty))
	r := strings.ToLower(strings.TrimSpace(role))

	out := make([]ProblemSummary, 0, len(b.order))
	for _, id := range b.order {
		p := b.problems[id]
		if diff != "" && strings.ToLower(p.Difficulty) != diff {
			continue
		}
		if r != "" && strings.ToLower(p.Role) != r {
			continue
		}
		out = append(out, ProblemSummary{
			ID:         p.ID,
			Title:      p.Title,
			Difficulty: p.Difficulty,
			Role:       p.Role,
		})
	}
	return out
}

// Get returns a problem by ID.
func (b *InMemoryProblemBank) Get(id string) (*Problem, error) {
	p, ok := b.problems[strings.TrimSpace(id)]
	if !ok {
		return nil, fmt.Errorf("problem not found: %q", id)
	}
	copyP := p
	return &copyP, nil
}
