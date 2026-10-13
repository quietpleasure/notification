package notification


type Message struct {
	Address []string
	Content []byte
	Subject string
}

type Attachment struct {
	Filename    string
	Content     []byte
	ContentType string
}