package web

import "github.com/delaneyj/kanban-comparison/kanban-datastar-go/sql/zz"

// BoardView aggregates data for rendering a board page
type BoardView struct {
	Board   *zz.GetBoardRes
	Lists   []ListView
	Users   []zz.ListUsersRes
	AllTags []zz.ListTagsRes
}

// ListView aggregates a list with its cards
type ListView struct {
	List  zz.ListsForBoardRes
	Cards []CardView
}

// CardView aggregates a card with its tags and comments
type CardView struct {
	Card     zz.CardsForBoardRes
	Tags     []zz.TagsForBoardRes
	Comments []CommentView
}

// CommentView wraps a comment with user info
type CommentView struct {
	Comment zz.CommentsForBoardRes
	User    *zz.ListUsersRes
}
