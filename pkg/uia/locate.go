package uia

import "fmt"

// AtPath walks sibling indexes from e. An empty path duplicates e.
// The caller must Release the result. Indexes are for the requested view;
// raw and control views number children differently.
func (e *Element) AtPath(view View, path []int) (*Element, error) {
	cur, err := e.Duplicate()
	if err != nil {
		return nil, err
	}
	for step, idx := range path {
		kids, err := cur.Children(view)
		_ = cur.Release()
		if err != nil {
			releaseAll(kids)
			return nil, err
		}
		if idx < 0 || idx >= len(kids) {
			releaseAll(kids)
			return nil, fmt.Errorf("uia: path index %d at step %d (children %d): %w", idx, step, len(kids), ErrNotFound)
		}
		next := kids[idx]
		kids[idx] = nil
		releaseAll(kids)
		cur = next
	}
	return cur, nil
}

// IndexPath returns the sibling-index path from e to target in view.
// An empty path means target is e. The search stops after max nodes
// (defaultDumpCount when max <= 0).
func (e *Element) IndexPath(view View, target *Element, max int) ([]int, error) {
	if target == nil {
		return nil, ErrReleased
	}
	paths, err := e.IndexPaths(view, []*Element{target}, max)
	if err != nil {
		return nil, err
	}
	if len(paths) != 1 || paths[0] == nil {
		return nil, ErrNotFound
	}
	return paths[0], nil
}

// IndexPaths returns the sibling-index path from e to each target in one walk.
// paths[i] is nil when targets[i] was not found. An empty non-nil path means
// that target is e. The walk stops when every target has a path, or after max
// nodes (defaultDumpCount when max <= 0). Stored paths are copies.
func (e *Element) IndexPaths(view View, targets []*Element, max int) ([][]int, error) {
	if e == nil {
		return nil, ErrReleased
	}
	out := make([][]int, len(targets))
	if len(targets) == 0 {
		return out, nil
	}
	found := make([]bool, len(targets))
	pending := 0
	for i, target := range targets {
		if target == nil {
			return nil, ErrReleased
		}
		same, err := e.client.Same(e, target)
		if err != nil {
			return nil, err
		}
		if same {
			out[i] = []int{}
			found[i] = true
			continue
		}
		pending++
	}
	if pending == 0 {
		return out, nil
	}
	if max <= 0 {
		max = defaultDumpCount
	}
	var visited int
	if err := indexPathsFrom(e, targets, found, out, nil, view, max, &visited, &pending); err != nil {
		return nil, err
	}
	return out, nil
}

func indexPathsFrom(node *Element, targets []*Element, found []bool, out [][]int, prefix []int, view View, max int, visited, pending *int) error {
	if *pending == 0 {
		return nil
	}
	kids, err := node.Children(view)
	if err != nil {
		return err
	}
	defer releaseAll(kids)
	for i, kid := range kids {
		*visited++
		if *visited > max {
			return fmt.Errorf("uia: index path exceeded %d nodes", max)
		}
		step := make([]int, len(prefix)+1)
		copy(step, prefix)
		step[len(prefix)] = i
		for ti, target := range targets {
			if found[ti] {
				continue
			}
			same, err := node.client.Same(kid, target)
			if err != nil {
				return err
			}
			if !same {
				continue
			}
			copied := make([]int, len(step))
			copy(copied, step)
			out[ti] = copied
			found[ti] = true
			*pending--
		}
		if *pending == 0 {
			return nil
		}
		if err := indexPathsFrom(kid, targets, found, out, step, view, max, visited, pending); err != nil {
			return err
		}
		if *pending == 0 {
			return nil
		}
	}
	return nil
}

// FindRuntimeID returns the element whose runtime id equals id.
// It tries a RuntimeId property condition first. Any miss or error falls
// back to a walk of view, which is what a provider that rejects the
// condition still needs. The caller must Release the result.
func (e *Element) FindRuntimeID(view View, id []int32, max int) (*Element, error) {
	if e == nil {
		return nil, ErrReleased
	}
	if len(id) == 0 {
		return nil, fmt.Errorf("uia: empty runtime id: %w", ErrNotFound)
	}
	if found, err := e.findByRuntimeIDCondition(id); err == nil && found != nil {
		return found, nil
	}
	if max <= 0 {
		max = defaultDumpCount
	}
	var visited int
	found, ok, err := findRuntimeID(e, view, id, max, &visited)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	return found, nil
}

func findRuntimeID(node *Element, view View, id []int32, max int, visited *int) (*Element, bool, error) {
	*visited++
	if *visited > max {
		return nil, false, fmt.Errorf("uia: runtime id search exceeded %d nodes", max)
	}
	got, err := node.RuntimeID()
	if hard(err) {
		return nil, false, err
	}
	if err == nil && equalRuntimeID(got, id) {
		dup, err := node.Duplicate()
		if err != nil {
			return nil, false, err
		}
		return dup, true, nil
	}
	kids, err := node.Children(view)
	if err != nil {
		return nil, false, err
	}
	for _, kid := range kids {
		found, ok, err := findRuntimeID(kid, view, id, max, visited)
		if err != nil || ok {
			releaseAll(kids)
			return found, ok, err
		}
	}
	releaseAll(kids)
	return nil, false, nil
}

func equalRuntimeID(a, b []int32) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
