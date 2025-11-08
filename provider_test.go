package xmlparsing

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Test item implementation
type TestItem struct {
	ID      string
	Name    string
	RefIDs  []string
	RefType string
}

func (t TestItem) String() string {
	return fmt.Sprintf("TestItem{ID: %s, Name: %s}", t.ID, t.Name)
}

func (t TestItem) Keys() []any {
	return []any{t.ID}
}

func (t TestItem) Type() string {
	return "TestItem"
}

func (t TestItem) References() ResolvingMap[TestItem] {
	if len(t.RefIDs) == 0 {
		return nil
	}

	resolvedRefs := make([]Resolved[TestItem], 0, len(t.RefIDs))
	for _, refID := range t.RefIDs {
		resolvedRefs = append(resolvedRefs, Resolved[TestItem]{
			Reference: refID,
			Category:  "test-category",
		})
	}

	return ResolvingMap[TestItem]{
		t.RefType: resolvedRefs,
	}
}

// Test root element
type TestRootElement struct {
	Items []TestItem
}

func (t TestRootElement) Children() []TestItem {
	return t.Items
}

// Test metadata
type TestMetadata struct {
	Version string
	Author  string
}

func TestXMLProvider_BasicUsage(t *testing.T) {
	provider := NewXMLProvider[TestItem, TestMetadata]()

	// Create test items
	rootElement := &TestRootElement{
		Items: []TestItem{
			{ID: "item1", Name: "First Item"},
			{ID: "item2", Name: "Second Item"},
		},
	}

	metadata := TestMetadata{
		Version: "1.0",
		Author:  "Test Author",
	}

	// Create a temporary XML file
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.xml")

	// Write test XML
	xmlContent := `<?xml version="1.0"?>
<root>
	<item>
		<id>item1</id>
		<name>First Item</name>
	</item>
	<item>
		<id>item2</id>
		<name>Second Item</name>
	</item>
</root>`
	err := os.WriteFile(testFile, []byte(xmlContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Since we're testing the provider structure, we'll add items directly
	for _, item := range rootElement.Items {
		parsedItem := ParsedItem[TestItem, TestMetadata]{
			Item:     item,
			Metadata: metadata,
			Path:     testFile,
		}
		for _, key := range item.Keys() {
			provider.items.Store(key, &parsedItem)
		}
		provider.mu.Lock()
		provider.array = append(provider.array, parsedItem)
		provider.mu.Unlock()
	}

	// Test Item retrieval
	item1 := provider.Item("item1")
	if item1 == nil {
		t.Fatal("Expected to find item1")
	}
	if item1.Item.Name != "First Item" {
		t.Errorf("Expected name 'First Item', got '%s'", item1.Item.Name)
	}
	if item1.Metadata.Version != "1.0" {
		t.Errorf("Expected version '1.0', got '%s'", item1.Metadata.Version)
	}

	// Test Count
	count := provider.Count()
	if count != 2 {
		t.Errorf("Expected count 2, got %d", count)
	}

	// Test Iterate
	itemCount := 0
	for range provider.Iterate() {
		itemCount++
	}
	if itemCount != 2 {
		t.Errorf("Expected to iterate over 2 items, got %d", itemCount)
	}

	// Test Filter
	filteredCount := 0
	for item := range provider.Filter(func(p ParsedItem[TestItem, TestMetadata]) bool {
		return p.Item.ID == "item1"
	}) {
		filteredCount++
		if item.Item.ID != "item1" {
			t.Errorf("Filter failed: expected item1, got %s", item.Item.ID)
		}
	}
	if filteredCount != 1 {
		t.Errorf("Expected to filter 1 item, got %d", filteredCount)
	}
}

func TestXMLProvider_Reset(t *testing.T) {
	provider := NewXMLProvider[TestItem, TestMetadata]()

	// Add items
	parsedItem := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item1", Name: "First Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path",
	}
	provider.items.Store("item1", &parsedItem)
	provider.mu.Lock()
	provider.array = append(provider.array, parsedItem)
	provider.mu.Unlock()

	// Verify item exists
	if provider.Count() != 1 {
		t.Errorf("Expected count 1 before reset, got %d", provider.Count())
	}

	// Reset
	provider.Reset()

	// Verify everything is cleared
	if provider.Count() != 0 {
		t.Errorf("Expected count 0 after reset, got %d", provider.Count())
	}

	if provider.Item("item1") != nil {
		t.Error("Expected item1 to be nil after reset")
	}
}

func TestXMLProvider_ReverseLookup(t *testing.T) {
	provider := NewXMLProvider[TestItem, TestMetadata]()

	// Create items with references
	item1 := TestItem{ID: "item1", Name: "First Item"}
	item2 := TestItem{
		ID:      "item2",
		Name:    "Second Item",
		RefIDs:  []string{"item1"},
		RefType: "TestItem",
	}

	// Add item1
	parsedItem1 := ParsedItem[TestItem, TestMetadata]{
		Item:     item1,
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path1",
	}
	provider.items.Store("item1", &parsedItem1)
	provider.mu.Lock()
	provider.array = append(provider.array, parsedItem1)
	provider.mu.Unlock()

	// Add item2 with references
	parsedItem2 := ParsedItem[TestItem, TestMetadata]{
		Item:     item2,
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path2",
	}
	provider.items.Store("item2", &parsedItem2)
	provider.mu.Lock()
	provider.array = append(provider.array, parsedItem2)
	provider.mu.Unlock()
	provider.addResolvable(item2)

	// Test reverse lookup
	refs, err := provider.ReverseLookup("TestItem", "item1")
	if err != nil {
		t.Fatalf("ReverseLookup failed: %v", err)
	}

	if len(refs) != 1 {
		t.Errorf("Expected 1 reference, got %d", len(refs))
	}

	if refs[0].Reference != "item1" {
		t.Errorf("Expected reference 'item1', got '%s'", refs[0].Reference)
	}
}

func TestDiffer_InLeftOnly(t *testing.T) {
	left := NewXMLProvider[TestItem, TestMetadata]()
	right := NewXMLProvider[TestItem, TestMetadata]()

	// Add items to left
	parsedItem1 := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item1", Name: "First Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path1",
	}
	parsedItem2 := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item2", Name: "Second Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path2",
	}
	left.items.Store("item1", &parsedItem1)
	left.items.Store("item2", &parsedItem2)
	left.mu.Lock()
	left.array = append(left.array, parsedItem1, parsedItem2)
	left.mu.Unlock()

	// Add only item2 to right
	parsedItem2Right := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item2", Name: "Second Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path2",
	}
	right.items.Store("item2", &parsedItem2Right)
	right.mu.Lock()
	right.array = append(right.array, parsedItem2Right)
	right.mu.Unlock()

	// Test differ
	differ := NewDiffer(left, right)
	leftOnly := differ.InLeftOnly()

	if len(leftOnly) != 1 {
		t.Errorf("Expected 1 item in left only, got %d", len(leftOnly))
	}

	if leftOnly[0].Item.ID != "item1" {
		t.Errorf("Expected item1 in left only, got %s", leftOnly[0].Item.ID)
	}
}

func TestDiffer_InRightOnly(t *testing.T) {
	left := NewXMLProvider[TestItem, TestMetadata]()
	right := NewXMLProvider[TestItem, TestMetadata]()

	// Add only item1 to left
	parsedItem1 := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item1", Name: "First Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path1",
	}
	left.items.Store("item1", &parsedItem1)
	left.mu.Lock()
	left.array = append(left.array, parsedItem1)
	left.mu.Unlock()

	// Add both items to right
	parsedItem1Right := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item1", Name: "First Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path1",
	}
	parsedItem2 := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item2", Name: "Second Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path2",
	}
	right.items.Store("item1", &parsedItem1Right)
	right.items.Store("item2", &parsedItem2)
	right.mu.Lock()
	right.array = append(right.array, parsedItem1Right, parsedItem2)
	right.mu.Unlock()

	// Test differ
	differ := NewDiffer(left, right)
	rightOnly := differ.InRightOnly()

	if len(rightOnly) != 1 {
		t.Errorf("Expected 1 item in right only, got %d", len(rightOnly))
	}

	if rightOnly[0].Item.ID != "item2" {
		t.Errorf("Expected item2 in right only, got %s", rightOnly[0].Item.ID)
	}
}

func TestDiffer_InBoth(t *testing.T) {
	left := NewXMLProvider[TestItem, TestMetadata]()
	right := NewXMLProvider[TestItem, TestMetadata]()

	// Add items to both
	parsedItem1 := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item1", Name: "First Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path1",
	}
	parsedItem2 := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item2", Name: "Second Item"},
		Metadata: TestMetadata{Version: "1.0"},
		Path:     "/test/path2",
	}
	left.items.Store("item1", &parsedItem1)
	left.items.Store("item2", &parsedItem2)
	left.mu.Lock()
	left.array = append(left.array, parsedItem1, parsedItem2)
	left.mu.Unlock()

	parsedItem1Right := ParsedItem[TestItem, TestMetadata]{
		Item:     TestItem{ID: "item1", Name: "First Item"},
		Metadata: TestMetadata{Version: "2.0"},
		Path:     "/test/path1",
	}
	right.items.Store("item1", &parsedItem1Right)
	right.mu.Lock()
	right.array = append(right.array, parsedItem1Right)
	right.mu.Unlock()

	// Test differ
	differ := NewDiffer(left, right)
	both := differ.InBoth()

	if len(both) != 1 {
		t.Errorf("Expected 1 item in both, got %d", len(both))
	}

	if both[0].Item.ID != "item1" {
		t.Errorf("Expected item1 in both, got %s", both[0].Item.ID)
	}
}
