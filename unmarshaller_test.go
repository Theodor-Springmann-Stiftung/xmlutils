package xmlparsing

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestXMLUnmarshaller_BasicUsage(t *testing.T) {
	xmlData := `<?xml version="1.0"?>
<root>
	<item id="1">First Item</item>
	<item id="2">Second Item</item>
	<!-- This is a comment -->
	<?target instruction?>
</root>`

	unmarshaller := NewXMLUnmarshaller()

	// Track what tokens we encounter
	startElements := []string{}
	endElements := []string{}
	textData := []string{}
	comments := []string{}
	procInsts := []string{}

	// Register handler for start elements
	unmarshaller.RegisterStartElementHandler(func(start xml.StartElement, decoder *xml.Decoder) (int, error) {
		startElements = append(startElements, start.Name.Local)
		return 0, nil // Return 0 to allow other handlers to process
	})

	// Register handler for end elements
	unmarshaller.RegisterEndElementHandler(func(end xml.EndElement, decoder *xml.Decoder) (int, error) {
		endElements = append(endElements, end.Name.Local)
		return 0, nil
	})

	// Register handler for text data
	unmarshaller.RegisterCharDataHandler(func(data xml.CharData, decoder *xml.Decoder) (int, error) {
		text := strings.TrimSpace(string(data))
		if text != "" {
			textData = append(textData, text)
		}
		return 0, nil
	})

	// Register handler for comments
	unmarshaller.RegisterCommentHandler(func(comment xml.Comment, decoder *xml.Decoder) (int, error) {
		comments = append(comments, strings.TrimSpace(string(comment)))
		return 0, nil
	})

	// Register handler for processing instructions
	unmarshaller.RegisterProcInstHandler(func(procInst xml.ProcInst, decoder *xml.Decoder) (int, error) {
		procInsts = append(procInsts, procInst.Target)
		return 0, nil
	})

	// Unmarshal the XML
	reader := strings.NewReader(xmlData)
	err := unmarshaller.Unmarshal(reader)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// Verify results
	if len(startElements) != 3 { // root, item, item
		t.Errorf("Expected 3 start elements, got %d: %v", len(startElements), startElements)
	}

	if len(endElements) != 3 {
		t.Errorf("Expected 3 end elements, got %d: %v", len(endElements), endElements)
	}

	if len(textData) != 2 { // "First Item", "Second Item"
		t.Errorf("Expected 2 text data, got %d: %v", len(textData), textData)
	}

	if len(comments) != 1 {
		t.Errorf("Expected 1 comment, got %d: %v", len(comments), comments)
	}

	// Note: XML declaration <?xml version="1.0"?> is also a processing instruction
	if len(procInsts) != 2 { // xml declaration + target instruction
		t.Errorf("Expected 2 processing instructions, got %d: %v", len(procInsts), procInsts)
	}
}

func TestXMLUnmarshaller_TokenConsumption(t *testing.T) {
	xmlData := `<root>
	<skip>
		<nested>Content</nested>
	</skip>
	<process>Data</process>
</root>`

	unmarshaller := NewXMLUnmarshaller()

	processedElements := []string{}

	// Handler that skips the entire "skip" element and its children
	unmarshaller.RegisterStartElementHandler(func(start xml.StartElement, decoder *xml.Decoder) (int, error) {
		if start.Name.Local == "skip" {
			// Skip this element and all its children by consuming tokens
			// We'll count: <nested>, text "Content", </nested>, </skip> = 4 tokens
			return 4, nil
		}
		processedElements = append(processedElements, start.Name.Local)
		return 0, nil
	})

	reader := strings.NewReader(xmlData)
	err := unmarshaller.Unmarshal(reader)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// Should have processed: root, process
	// Should NOT have processed: skip, nested
	if len(processedElements) != 2 {
		t.Errorf("Expected 2 processed elements, got %d: %v", len(processedElements), processedElements)
	}

	hasRoot := false
	hasProcess := false
	for _, elem := range processedElements {
		if elem == "root" {
			hasRoot = true
		}
		if elem == "process" {
			hasProcess = true
		}
	}

	if !hasRoot || !hasProcess {
		t.Errorf("Expected 'root' and 'process' elements, got: %v", processedElements)
	}
}

func TestXMLUnmarshaller_MultipleHandlers(t *testing.T) {
	xmlData := `<root><item>Test</item></root>`

	unmarshaller := NewXMLUnmarshaller()

	handler1Called := false
	handler2Called := false

	// First handler returns 0, so second handler should also be called
	unmarshaller.RegisterStartElementHandler(func(start xml.StartElement, decoder *xml.Decoder) (int, error) {
		if start.Name.Local == "item" {
			handler1Called = true
		}
		return 0, nil // Don't consume
	})

	// Second handler should also be called for "item"
	unmarshaller.RegisterStartElementHandler(func(start xml.StartElement, decoder *xml.Decoder) (int, error) {
		if start.Name.Local == "item" {
			handler2Called = true
		}
		return 0, nil
	})

	reader := strings.NewReader(xmlData)
	err := unmarshaller.Unmarshal(reader)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !handler1Called {
		t.Error("Handler 1 was not called")
	}

	if !handler2Called {
		t.Error("Handler 2 was not called")
	}
}

func TestXMLUnmarshaller_ConsumingHandler(t *testing.T) {
	xmlData := `<root><item>Test</item></root>`

	unmarshaller := NewXMLUnmarshaller()

	handler1Called := false
	handler2Called := false

	// First handler consumes the token, so second handler should NOT be called
	unmarshaller.RegisterStartElementHandler(func(start xml.StartElement, decoder *xml.Decoder) (int, error) {
		if start.Name.Local == "item" {
			handler1Called = true
			return 1, nil // Consume this token
		}
		return 0, nil
	})

	// Second handler should NOT be called for "item" because first handler consumed it
	unmarshaller.RegisterStartElementHandler(func(start xml.StartElement, decoder *xml.Decoder) (int, error) {
		if start.Name.Local == "item" {
			handler2Called = true
		}
		return 0, nil
	})

	reader := strings.NewReader(xmlData)
	err := unmarshaller.Unmarshal(reader)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !handler1Called {
		t.Error("Handler 1 was not called")
	}

	if handler2Called {
		t.Error("Handler 2 should not have been called because handler 1 consumed the token")
	}
}
