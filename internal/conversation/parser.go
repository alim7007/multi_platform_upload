package conversation

import (
	"encoding/json"
	"fmt"
	"os"
)

// Comment represents a single comment in the conversation
type Comment struct {
	ID      string  `json:"id"`
	Parent  *string `json:"parent"` // pointer to handle null values properly
	Account string  `json:"account"`
	Text    string  `json:"text"`
	Mention *string `json:"mention"`
}

// Conversation holds all comments
type Conversation struct {
	Comments []Comment `json:"comments"`
}

// CommentTree represents the organized comment structure
type CommentTree struct {
	TopLevel []*TreeNode
	ByID     map[string]*TreeNode
	PostedIDs map[string]string // maps internal IDs to YouTube comment IDs
}

// TreeNode represents a comment and its replies
type TreeNode struct {
	Comment  Comment
	Replies  []*TreeNode
	PostedID string // YouTube comment ID after posting
	Level    int    // nesting level (0 for top-level)
}

// Load reads and parses the conversation file
func Load(filename string) (*Conversation, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read conversation file: %w", err)
	}

	var conv Conversation
	if err := json.Unmarshal(data, &conv); err != nil {
		return nil, fmt.Errorf("failed to parse conversation: %w", err)
	}

	return &conv, nil
}

// BuildTree constructs a tree structure from flat comments
func (c *Conversation) BuildTree() (*CommentTree, error) {
	tree := &CommentTree{
		TopLevel:  make([]*TreeNode, 0),
		ByID:      make(map[string]*TreeNode),
		PostedIDs: make(map[string]string),
	}

	// First pass: create all nodes
	for _, comment := range c.Comments {
		node := &TreeNode{
			Comment: comment,
			Replies: make([]*TreeNode, 0),
			Level:   0, // will be set properly in second pass
		}
		tree.ByID[comment.ID] = node
	}

	// Second pass: build parent-child relationships and set levels
	for _, comment := range c.Comments {
		node := tree.ByID[comment.ID]
		
		if comment.Parent == nil {
			// Top-level comment
			node.Level = 0
			tree.TopLevel = append(tree.TopLevel, node)
		} else {
			// Reply to another comment
			parent, exists := tree.ByID[*comment.Parent]
			if !exists {
				return nil, fmt.Errorf("parent comment '%s' not found for comment '%s'", *comment.Parent, comment.ID)
			}
			node.Level = parent.Level + 1
			parent.Replies = append(parent.Replies, node)
		}
	}

	return tree, nil
}

// GetPostOrder returns comments in the order they should be posted
// Parents are always posted before their children
func (t *CommentTree) GetPostOrder() []*TreeNode {
	var order []*TreeNode
	
	// Process each top-level comment and its replies
	for _, topLevel := range t.TopLevel {
		order = append(order, t.traverseDepthFirst(topLevel)...)
	}
	
	return order
}

// traverseDepthFirst performs a depth-first traversal of the comment tree
func (t *CommentTree) traverseDepthFirst(node *TreeNode) []*TreeNode {
	result := []*TreeNode{node}
	
	for _, reply := range node.Replies {
		result = append(result, t.traverseDepthFirst(reply)...)
	}
	
	return result
}

// GetStatistics returns statistics about the comment tree
func (t *CommentTree) GetStatistics() map[string]int {
	stats := make(map[string]int)
	stats["total"] = len(t.ByID)
	stats["top_level"] = len(t.TopLevel)
	
	// Count comments by level
	maxLevel := 0
	for _, node := range t.ByID {
		levelKey := fmt.Sprintf("level_%d", node.Level)
		stats[levelKey]++
		if node.Level > maxLevel {
			maxLevel = node.Level
		}
	}
	stats["max_depth"] = maxLevel
	
	// Count comments by account
	accountCounts := make(map[string]int)
	for _, node := range t.ByID {
		accountCounts[node.Comment.Account]++
	}
	
	for account, count := range accountCounts {
		stats[fmt.Sprintf("account_%s", account)] = count
	}
	
	return stats
}

// FindNode finds a node by its internal ID
func (t *CommentTree) FindNode(id string) (*TreeNode, bool) {
	node, exists := t.ByID[id]
	return node, exists
}

// SetPostedID stores the YouTube comment ID for an internal comment ID
func (t *CommentTree) SetPostedID(internalID, youtubeID string) error {
	node, exists := t.ByID[internalID]
	if !exists {
		return fmt.Errorf("comment with ID '%s' not found", internalID)
	}
	node.PostedID = youtubeID
	t.PostedIDs[internalID] = youtubeID
	return nil
}

// GetPostedID retrieves the YouTube comment ID for an internal comment ID
func (t *CommentTree) GetPostedID(internalID string) (string, bool) {
	id, exists := t.PostedIDs[internalID]
	return id, exists
}

// Validate checks if the conversation structure is valid
func (c *Conversation) Validate() error {
	if len(c.Comments) == 0 {
		return fmt.Errorf("conversation is empty")
	}

	// Check for duplicate IDs
	seen := make(map[string]bool)
	for _, comment := range c.Comments {
		if comment.ID == "" {
			return fmt.Errorf("comment missing ID")
		}
		if seen[comment.ID] {
			return fmt.Errorf("duplicate comment ID: %s", comment.ID)
		}
		seen[comment.ID] = true

		if comment.Account == "" {
			return fmt.Errorf("comment %s missing account", comment.ID)
		}
		if comment.Text == "" {
			return fmt.Errorf("comment %s missing text", comment.ID)
		}
	}

	// Validate parent references
	for _, comment := range c.Comments {
		if comment.Parent != nil {
			if !seen[*comment.Parent] {
				return fmt.Errorf("comment %s references non-existent parent: %s", comment.ID, *comment.Parent)
			}
		}
	}

	// NEW: Check all replies point to top-level comments only (YouTube 2-level limit)
	for _, comment := range c.Comments {
		if comment.Parent != nil {
			parent := c.getCommentByID(*comment.Parent)
			if parent == nil {
				return fmt.Errorf("comment %s: parent '%s' not found", comment.ID, *comment.Parent)
			}
			if parent.Parent != nil {
				return fmt.Errorf("comment %s: parent '%s' is not a top-level comment (YouTube allows only 2 levels)", 
					comment.ID, *comment.Parent)
			}
		}
	}

	// Check for circular references
	if err := c.checkCircularReferences(); err != nil {
		return err
	}

	return nil
}

// checkCircularReferences detects circular parent-child relationships
func (c *Conversation) checkCircularReferences() error {
	// Build parent map
	parentMap := make(map[string]string)
	for _, comment := range c.Comments {
		if comment.Parent != nil {
			parentMap[comment.ID] = *comment.Parent
		}
	}

	// Check each comment for circular references
	for _, comment := range c.Comments {
		visited := make(map[string]bool)
		current := comment.ID
		
		for {
			if visited[current] {
				return fmt.Errorf("circular reference detected involving comment: %s", comment.ID)
			}
			visited[current] = true
			
			parent, hasParent := parentMap[current]
			if !hasParent {
				break // Reached a top-level comment
			}
			current = parent
		}
	}

	return nil
}

// getCommentByID finds a comment by its ID
func (c *Conversation) getCommentByID(id string) *Comment {
	for i := range c.Comments {
		if c.Comments[i].ID == id {
			return &c.Comments[i]
		}
	}
	return nil
}