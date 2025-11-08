package xmlparsing

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
)

// TokenHandler represents a function that handles an XML token.
// It returns the number of tokens consumed (0 if not handled, >0 if handled).
type TokenHandler func(token xml.Token, decoder *xml.Decoder) (int, error)

// StartElementHandler handles xml.StartElement tokens.
type StartElementHandler func(start xml.StartElement, decoder *xml.Decoder) (int, error)

// EndElementHandler handles xml.EndElement tokens.
type EndElementHandler func(end xml.EndElement, decoder *xml.Decoder) (int, error)

// CharDataHandler handles xml.CharData tokens (text content).
type CharDataHandler func(data xml.CharData, decoder *xml.Decoder) (int, error)

// CommentHandler handles xml.Comment tokens.
type CommentHandler func(comment xml.Comment, decoder *xml.Decoder) (int, error)

// ProcInstHandler handles xml.ProcInst tokens (processing instructions).
type ProcInstHandler func(procInst xml.ProcInst, decoder *xml.Decoder) (int, error)

// XMLUnmarshaller provides a flexible way to unmarshal complex XML documents
// by registering custom handlers for different token types.
type XMLUnmarshaller struct {
	// Handlers for different token types
	startElementHandlers []StartElementHandler
	endElementHandlers   []EndElementHandler
	charDataHandlers     []CharDataHandler
	commentHandlers      []CommentHandler
	procInstHandlers     []ProcInstHandler

	// Generic token handler as a fallback
	tokenHandlers []TokenHandler
}

// NewXMLUnmarshaller creates a new XMLUnmarshaller instance.
func NewXMLUnmarshaller() *XMLUnmarshaller {
	return &XMLUnmarshaller{
		startElementHandlers: make([]StartElementHandler, 0),
		endElementHandlers:   make([]EndElementHandler, 0),
		charDataHandlers:     make([]CharDataHandler, 0),
		commentHandlers:      make([]CommentHandler, 0),
		procInstHandlers:     make([]ProcInstHandler, 0),
		tokenHandlers:        make([]TokenHandler, 0),
	}
}

// RegisterStartElementHandler registers a handler for start element tokens.
func (u *XMLUnmarshaller) RegisterStartElementHandler(handler StartElementHandler) {
	u.startElementHandlers = append(u.startElementHandlers, handler)
}

// RegisterEndElementHandler registers a handler for end element tokens.
func (u *XMLUnmarshaller) RegisterEndElementHandler(handler EndElementHandler) {
	u.endElementHandlers = append(u.endElementHandlers, handler)
}

// RegisterCharDataHandler registers a handler for character data (text) tokens.
func (u *XMLUnmarshaller) RegisterCharDataHandler(handler CharDataHandler) {
	u.charDataHandlers = append(u.charDataHandlers, handler)
}

// RegisterCommentHandler registers a handler for comment tokens.
func (u *XMLUnmarshaller) RegisterCommentHandler(handler CommentHandler) {
	u.commentHandlers = append(u.commentHandlers, handler)
}

// RegisterProcInstHandler registers a handler for processing instruction tokens.
func (u *XMLUnmarshaller) RegisterProcInstHandler(handler ProcInstHandler) {
	u.procInstHandlers = append(u.procInstHandlers, handler)
}

// RegisterTokenHandler registers a generic token handler as a fallback.
func (u *XMLUnmarshaller) RegisterTokenHandler(handler TokenHandler) {
	u.tokenHandlers = append(u.tokenHandlers, handler)
}

// Unmarshal processes the XML from the reader, calling registered handlers for each token.
// Handlers that return 0 allow other handlers to process the same token.
// Handlers that return >0 cause the unmarshaller to skip that many tokens.
func (u *XMLUnmarshaller) Unmarshal(reader io.Reader) error {
	decoder := xml.NewDecoder(reader)
	tokensToSkip := 0

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading token: %w", err)
		}

		// If we need to skip tokens, decrement the counter and continue
		if tokensToSkip > 0 {
			tokensToSkip--
			continue
		}

		// Process the token based on its type
		consumed, err := u.processToken(token, decoder)
		if err != nil {
			return err
		}

		// If tokens were consumed, skip that many tokens on subsequent iterations
		if consumed > 0 {
			tokensToSkip = consumed - 1 // -1 because we already consumed the current token
		}
	}

	return nil
}

// processToken dispatches the token to the appropriate handlers.
func (u *XMLUnmarshaller) processToken(token xml.Token, decoder *xml.Decoder) (int, error) {
	var totalConsumed int

	switch t := token.(type) {
	case xml.StartElement:
		consumed, err := u.handleStartElement(t, decoder)
		if err != nil {
			return 0, err
		}
		totalConsumed = consumed

	case xml.EndElement:
		consumed, err := u.handleEndElement(t, decoder)
		if err != nil {
			return 0, err
		}
		totalConsumed = consumed

	case xml.CharData:
		consumed, err := u.handleCharData(t, decoder)
		if err != nil {
			return 0, err
		}
		totalConsumed = consumed

	case xml.Comment:
		consumed, err := u.handleComment(t, decoder)
		if err != nil {
			return 0, err
		}
		totalConsumed = consumed

	case xml.ProcInst:
		consumed, err := u.handleProcInst(t, decoder)
		if err != nil {
			return 0, err
		}
		totalConsumed = consumed

	default:
		// Try generic token handlers
		consumed, err := u.handleGenericToken(token, decoder)
		if err != nil {
			return 0, err
		}
		totalConsumed = consumed
	}

	return totalConsumed, nil
}

// handleStartElement calls all registered start element handlers.
func (u *XMLUnmarshaller) handleStartElement(start xml.StartElement, decoder *xml.Decoder) (int, error) {
	for _, handler := range u.startElementHandlers {
		consumed, err := handler(start, decoder)
		if err != nil {
			return 0, fmt.Errorf("error in start element handler: %w", err)
		}
		if consumed > 0 {
			return consumed, nil
		}
	}
	return 0, nil
}

// handleEndElement calls all registered end element handlers.
func (u *XMLUnmarshaller) handleEndElement(end xml.EndElement, decoder *xml.Decoder) (int, error) {
	for _, handler := range u.endElementHandlers {
		consumed, err := handler(end, decoder)
		if err != nil {
			return 0, fmt.Errorf("error in end element handler: %w", err)
		}
		if consumed > 0 {
			return consumed, nil
		}
	}
	return 0, nil
}

// handleCharData calls all registered character data handlers.
func (u *XMLUnmarshaller) handleCharData(data xml.CharData, decoder *xml.Decoder) (int, error) {
	for _, handler := range u.charDataHandlers {
		consumed, err := handler(data, decoder)
		if err != nil {
			return 0, fmt.Errorf("error in char data handler: %w", err)
		}
		if consumed > 0 {
			return consumed, nil
		}
	}
	return 0, nil
}

// handleComment calls all registered comment handlers.
func (u *XMLUnmarshaller) handleComment(comment xml.Comment, decoder *xml.Decoder) (int, error) {
	for _, handler := range u.commentHandlers {
		consumed, err := handler(comment, decoder)
		if err != nil {
			return 0, fmt.Errorf("error in comment handler: %w", err)
		}
		if consumed > 0 {
			return consumed, nil
		}
	}
	return 0, nil
}

// handleProcInst calls all registered processing instruction handlers.
func (u *XMLUnmarshaller) handleProcInst(procInst xml.ProcInst, decoder *xml.Decoder) (int, error) {
	for _, handler := range u.procInstHandlers {
		consumed, err := handler(procInst, decoder)
		if err != nil {
			return 0, fmt.Errorf("error in processing instruction handler: %w", err)
		}
		if consumed > 0 {
			return consumed, nil
		}
	}
	return 0, nil
}

// handleGenericToken calls all registered generic token handlers.
func (u *XMLUnmarshaller) handleGenericToken(token xml.Token, decoder *xml.Decoder) (int, error) {
	for _, handler := range u.tokenHandlers {
		consumed, err := handler(token, decoder)
		if err != nil {
			return 0, fmt.Errorf("error in token handler: %w", err)
		}
		if consumed > 0 {
			return consumed, nil
		}
	}
	return 0, nil
}

// UnmarshalFile is a convenience function that opens a file and unmarshals it.
func (u *XMLUnmarshaller) UnmarshalFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	return u.Unmarshal(file)
}
