package util

import (
	"testing"
	"time"
)

// Test structs for comprehensive testing including nested cases
type TestStruct struct {
	StringField  string
	IntField     int
	FloatField   float64
	BoolField    bool
	PtrField     *string
	TimeField    time.Time
	SliceField   []string
	MapField     map[string]int
	NestedStruct NestedTestStruct
	PtrToNested  *NestedTestStruct
}

type NestedTestStruct struct {
	Name       string
	Value      int
	IsActive   bool
	Tags       []string
	DeepNested DeepNestedStruct
	PtrToDeep  *DeepNestedStruct
}

type DeepNestedStruct struct {
	ID       string
	Count    int
	Metadata map[string]string
}

func TestMergeStructs_BasicMerging(t *testing.T) {
	t.Run("BasicFieldMerging", func(t *testing.T) {
		// Setup
		strPtr := "pointer_value"
		testTime := time.Now()

		dst := &TestStruct{
			StringField: "existing_string", // Should not be overwritten (non-zero)
			IntField:    0,                 // Should be overwritten (zero)
			FloatField:  0.0,               // Should be overwritten (zero)
			BoolField:   false,             // Should be overwritten (zero)
			PtrField:    nil,               // Should be overwritten (zero)
			TimeField:   time.Time{},       // Should be overwritten (zero)
			SliceField:  nil,               // Should be overwritten (zero)
			MapField:    nil,               // Should be overwritten (zero)
		}

		src := &TestStruct{
			StringField: "src_string",
			IntField:    42,
			FloatField:  3.14,
			BoolField:   true,
			PtrField:    &strPtr,
			TimeField:   testTime,
			SliceField:  []string{"item1", "item2"},
			MapField:    map[string]int{"key1": 1, "key2": 2},
		}

		// Execute
		err := MergeStructs(dst, src)

		// Assert
		if err != nil {
			t.Fatalf("MergeStructs failed: %v", err)
		}

		// StringField should remain unchanged (was non-zero)
		if dst.StringField != "existing_string" {
			t.Errorf("Expected StringField to remain 'existing_string', got '%s'", dst.StringField)
		}

		// IntField should be updated (was zero)
		if dst.IntField != 42 {
			t.Errorf("Expected IntField to be 42, got %d", dst.IntField)
		}

		// FloatField should be updated (was zero)
		if dst.FloatField != 3.14 {
			t.Errorf("Expected FloatField to be 3.14, got %f", dst.FloatField)
		}

		// BoolField should be updated (was zero/false)
		if dst.BoolField != true {
			t.Errorf("Expected BoolField to be true, got %t", dst.BoolField)
		}

		// PtrField should be updated (was nil)
		if dst.PtrField == nil || *dst.PtrField != "pointer_value" {
			t.Errorf("Expected PtrField to be pointer to 'pointer_value', got %v", dst.PtrField)
		}

		// TimeField should be updated (was zero time)
		if dst.TimeField != testTime {
			t.Errorf("Expected TimeField to be %v, got %v", testTime, dst.TimeField)
		}

		// SliceField should be updated (was nil)
		if len(dst.SliceField) != 2 || dst.SliceField[0] != "item1" || dst.SliceField[1] != "item2" {
			t.Errorf("Expected SliceField to be ['item1', 'item2'], got %v", dst.SliceField)
		}

		// MapField should be updated (was nil)
		if len(dst.MapField) != 2 || dst.MapField["key1"] != 1 || dst.MapField["key2"] != 2 {
			t.Errorf("Expected MapField to be map[key1:1 key2:2], got %v", dst.MapField)
		}
	})
}

func TestMergeStructs_NestedStructs(t *testing.T) {
	t.Run("NestedStructMerging", func(t *testing.T) {
		// Setup - dst has some nested fields populated, some empty
		dst := &TestStruct{
			StringField: "keep_this",
			NestedStruct: NestedTestStruct{
				Name:     "existing_name", // Should keep
				Value:    0,               // Should merge
				IsActive: false,           // Should merge
				Tags:     nil,             // Should merge
				DeepNested: DeepNestedStruct{
					ID:    "existing_id", // Should keep
					Count: 0,             // Should merge
				},
			},
		}

		src := &TestStruct{
			StringField: "replace_me",
			NestedStruct: NestedTestStruct{
				Name:     "new_name",
				Value:    100,
				IsActive: true,
				Tags:     []string{"tag1", "tag2"},
				DeepNested: DeepNestedStruct{
					ID:       "new_id",
					Count:    42,
					Metadata: map[string]string{"key": "value"},
				},
			},
		}

		// Execute
		err := MergeStructs(dst, src)

		// Assert
		if err != nil {
			t.Fatalf("MergeStructs failed: %v", err)
		}

		// Top-level field should remain (non-zero)
		if dst.StringField != "keep_this" {
			t.Errorf("Expected StringField to remain 'keep_this', got '%s'", dst.StringField)
		}

		// Nested struct fields should merge appropriately
		if dst.NestedStruct.Name != "existing_name" {
			t.Errorf("Expected nested Name to remain 'existing_name', got '%s'", dst.NestedStruct.Name)
		}

		if dst.NestedStruct.Value != 100 {
			t.Errorf("Expected nested Value to be merged to 100, got %d", dst.NestedStruct.Value)
		}

		if dst.NestedStruct.IsActive != true {
			t.Errorf("Expected nested IsActive to be merged to true, got %t", dst.NestedStruct.IsActive)
		}

		if len(dst.NestedStruct.Tags) != 2 || dst.NestedStruct.Tags[0] != "tag1" {
			t.Errorf("Expected nested Tags to be merged, got %v", dst.NestedStruct.Tags)
		}

		// Deep nested fields
		if dst.NestedStruct.DeepNested.ID != "existing_id" {
			t.Errorf("Expected deep nested ID to remain 'existing_id', got '%s'", dst.NestedStruct.DeepNested.ID)
		}

		if dst.NestedStruct.DeepNested.Count != 42 {
			t.Errorf("Expected deep nested Count to be merged to 42, got %d", dst.NestedStruct.DeepNested.Count)
		}

		if dst.NestedStruct.DeepNested.Metadata["key"] != "value" {
			t.Errorf("Expected deep nested Metadata to be merged, got %v", dst.NestedStruct.DeepNested.Metadata)
		}
	})
}

func TestMergeStructs_PointerToNestedStructs(t *testing.T) {
	t.Run("PointerToNestedStructMerging", func(t *testing.T) {
		// Setup - dst has nil pointer to nested struct, src has populated one
		dst := &TestStruct{
			StringField: "existing",
			PtrToNested: nil, // Should be replaced with src's nested struct
		}

		src := &TestStruct{
			StringField: "new_string",
			PtrToNested: &NestedTestStruct{
				Name:     "nested_name",
				Value:    200,
				IsActive: true,
				Tags:     []string{"nested_tag"},
				DeepNested: DeepNestedStruct{
					ID:       "deep_id",
					Count:    99,
					Metadata: map[string]string{"nested": "data"},
				},
			},
		}

		// Execute
		err := MergeStructs(dst, src)

		// Assert
		if err != nil {
			t.Fatalf("MergeStructs failed: %v", err)
		}

		// StringField should remain (non-zero)
		if dst.StringField != "existing" {
			t.Errorf("Expected StringField to remain 'existing', got '%s'", dst.StringField)
		}

		// PtrToNested should be populated (was nil)
		if dst.PtrToNested == nil {
			t.Fatal("Expected PtrToNested to be populated, got nil")
		}

		if dst.PtrToNested.Name != "nested_name" {
			t.Errorf("Expected PtrToNested.Name to be 'nested_name', got '%s'", dst.PtrToNested.Name)
		}

		if dst.PtrToNested.Value != 200 {
			t.Errorf("Expected PtrToNested.Value to be 200, got %d", dst.PtrToNested.Value)
		}

		if dst.PtrToNested.DeepNested.ID != "deep_id" {
			t.Errorf("Expected deep nested ID to be 'deep_id', got '%s'", dst.PtrToNested.DeepNested.ID)
		}
	})
}

func TestMergeStructs_PartialNestedMerging(t *testing.T) {
	t.Run("PartialNestedStructMerging", func(t *testing.T) {
		// Setup - both dst and src have partially populated nested structs
		deepPtr := &DeepNestedStruct{
			ID:    "existing_deep_id",
			Count: 0, // Should be merged
		}

		dst := &TestStruct{
			NestedStruct: NestedTestStruct{
				Name:      "existing_nested_name", // Should keep
				Value:     0,                      // Should merge
				IsActive:  false,                  // Should merge
				Tags:      []string{"existing"},   // Should keep
				PtrToDeep: deepPtr,
			},
		}

		src := &TestStruct{
			NestedStruct: NestedTestStruct{
				Name:     "new_nested_name",
				Value:    300,
				IsActive: true,
				Tags:     []string{"new1", "new2"},
				PtrToDeep: &DeepNestedStruct{
					ID:       "new_deep_id",
					Count:    77,
					Metadata: map[string]string{"src": "metadata"},
				},
			},
		}

		// Execute
		err := MergeStructs(dst, src)

		// Assert
		if err != nil {
			t.Fatalf("MergeStructs failed: %v", err)
		}

		// Nested struct fields should merge appropriately
		if dst.NestedStruct.Name != "existing_nested_name" {
			t.Errorf("Expected nested Name to remain 'existing_nested_name', got '%s'", dst.NestedStruct.Name)
		}

		if dst.NestedStruct.Value != 300 {
			t.Errorf("Expected nested Value to be merged to 300, got %d", dst.NestedStruct.Value)
		}

		if dst.NestedStruct.IsActive != true {
			t.Errorf("Expected nested IsActive to be merged to true, got %t", dst.NestedStruct.IsActive)
		}

		// Tags should remain (was non-nil)
		if len(dst.NestedStruct.Tags) != 1 || dst.NestedStruct.Tags[0] != "existing" {
			t.Errorf("Expected nested Tags to remain ['existing'], got %v", dst.NestedStruct.Tags)
		}

		// PtrToDeep should remain the same pointer (was non-nil)
		if dst.NestedStruct.PtrToDeep != deepPtr {
			t.Error("Expected PtrToDeep to remain the same pointer")
		}

		// But the Count field within it should be merged (was zero)
		if dst.NestedStruct.PtrToDeep.Count != 77 {
			t.Errorf("Expected deep nested Count to be merged to 77, got %d", dst.NestedStruct.PtrToDeep.Count)
		}

		// ID should remain (was non-zero)
		if dst.NestedStruct.PtrToDeep.ID != "existing_deep_id" {
			t.Errorf("Expected deep nested ID to remain 'existing_deep_id', got '%s'", dst.NestedStruct.PtrToDeep.ID)
		}

		// Metadata should be merged (was nil)
		if dst.NestedStruct.PtrToDeep.Metadata["src"] != "metadata" {
			t.Errorf("Expected deep nested Metadata to be merged, got %v", dst.NestedStruct.PtrToDeep.Metadata)
		}
	})
}

func TestMergeStructs_ErrorCases(t *testing.T) {
	t.Run("NonPointerDst", func(t *testing.T) {
		dst := TestStruct{}
		src := &TestStruct{}

		err := MergeStructs(dst, src) // dst is not a pointer

		if err == nil {
			t.Error("Expected error for non-pointer dst, got nil")
		}
	})

	t.Run("NonPointerSrc", func(t *testing.T) {
		dst := &TestStruct{}
		src := TestStruct{}

		// mergo is more flexible and doesn't require src to be a pointer
		// This is actually acceptable behavior
		err := MergeStructs(dst, src)

		if err != nil {
			t.Errorf("MergeStructs failed unexpectedly: %v", err)
		}
	})

	t.Run("DifferentStructTypes", func(t *testing.T) {
		type DifferentStruct struct {
			Field1 string
			Field2 int
		}

		dst := &TestStruct{}
		src := &DifferentStruct{}

		err := MergeStructs(dst, src)

		if err == nil {
			t.Error("Expected error for different struct types, got nil")
		}
	})
}

func TestMergeStructs_EdgeCases(t *testing.T) {
	t.Run("EmptyStructs", func(t *testing.T) {
		dst := &TestStruct{}
		src := &TestStruct{}

		err := MergeStructs(dst, src)

		if err != nil {
			t.Errorf("MergeStructs failed on empty structs: %v", err)
		}
	})

	t.Run("SamePointer", func(t *testing.T) {
		s := &TestStruct{StringField: "test"}

		err := MergeStructs(s, s)

		if err != nil {
			t.Errorf("MergeStructs failed on same pointer: %v", err)
		}

		if s.StringField != "test" {
			t.Errorf("Expected field to remain unchanged, got '%s'", s.StringField)
		}
	})

	t.Run("ComplexNestedScenario", func(t *testing.T) {
		// Real-world scenario: dst has some fields from user input,
		// src has defaults/existing data from database
		dst := &TestStruct{
			StringField: "user_provided", // User provided this
			IntField:    0,               // User didn't provide this
			NestedStruct: NestedTestStruct{
				Name:     "user_nested_name", // User provided this
				Value:    0,                  // User didn't provide this
				IsActive: false,              // User didn't provide this (zero value)
				DeepNested: DeepNestedStruct{
					ID:    "", // User didn't provide this
					Count: 5,  // User provided this
				},
			},
		}

		src := &TestStruct{
			StringField: "db_value",
			IntField:    999,
			FloatField:  1.23,
			NestedStruct: NestedTestStruct{
				Name:     "db_nested_name",
				Value:    888,
				IsActive: true,
				Tags:     []string{"default_tag"},
				DeepNested: DeepNestedStruct{
					ID:       "db_deep_id",
					Count:    777,
					Metadata: map[string]string{"default": "metadata"},
				},
			},
		}

		err := MergeStructs(dst, src)

		if err != nil {
			t.Fatalf("MergeStructs failed: %v", err)
		}

		// Should keep user-provided values
		if dst.StringField != "user_provided" {
			t.Errorf("Should keep user-provided StringField")
		}

		if dst.NestedStruct.Name != "user_nested_name" {
			t.Errorf("Should keep user-provided nested Name")
		}

		if dst.NestedStruct.DeepNested.Count != 5 {
			t.Errorf("Should keep user-provided deep Count")
		}

		// Should merge database defaults for missing fields
		if dst.IntField != 999 {
			t.Errorf("Should merge db IntField")
		}

		if dst.FloatField != 1.23 {
			t.Errorf("Should merge db FloatField")
		}

		if dst.NestedStruct.Value != 888 {
			t.Errorf("Should merge db nested Value")
		}

		if dst.NestedStruct.IsActive != true {
			t.Errorf("Should merge db nested IsActive")
		}

		if dst.NestedStruct.DeepNested.ID != "db_deep_id" {
			t.Errorf("Should merge db deep ID")
		}

		if dst.NestedStruct.DeepNested.Metadata["default"] != "metadata" {
			t.Errorf("Should merge db deep Metadata")
		}
	})
}
