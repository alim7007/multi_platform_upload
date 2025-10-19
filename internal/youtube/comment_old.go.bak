package youtube

import (
	"fmt"

	"google.golang.org/api/youtube/v3"
)

// PostTopLevelComment posts a top-level comment on a video
func (c *Client) PostTopLevelComment(videoID, text string) (string, error) {
	comment := &youtube.Comment{
		Snippet: &youtube.CommentSnippet{
			TextOriginal: text,
		},
	}

	commentThread := &youtube.CommentThread{
		Snippet: &youtube.CommentThreadSnippet{
			VideoId:         videoID,
			TopLevelComment: comment,
		},
	}

	call := c.Service.CommentThreads.Insert([]string{"snippet"}, commentThread)
	response, err := call.Do()
	if err != nil {
		return "", fmt.Errorf("failed to post comment: %w", err)
	}

	// Return the actual comment ID, not the thread ID
	return response.Snippet.TopLevelComment.Id, nil
}

// PostReply posts a reply to an existing comment
func (c *Client) PostReply(parentCommentID, text string) (string, error) {
	comment := &youtube.Comment{
		Snippet: &youtube.CommentSnippet{
			ParentId:     parentCommentID,
			TextOriginal: text,
		},
	}

	call := c.Service.Comments.Insert([]string{"snippet"}, comment)
	response, err := call.Do()
	if err != nil {
		return "", fmt.Errorf("failed to post reply: %w", err)
	}

	return response.Id, nil
}