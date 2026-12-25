package announcements

type Announcement struct {
	ID             int64
	MarkdownFileID int64
	Title          string
	Description    string
}

type CreateAnnouncementInput struct {
	Title          string
	Description    string
	MarkdownFileID int64
}

type UpdateAnnouncementInput struct {
	Title          *string
	Description    *string
	MarkdownFileID *int64
	Content        *string
}
