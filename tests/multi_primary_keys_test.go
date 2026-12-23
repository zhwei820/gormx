package tests_test

import (
	"context"
	"reflect"
	"sort"
	"testing"

	"gorm.io/gorm"
	. "gorm.io/gorm/utils/tests"
)

type Blog struct {
	ID         uint   `gorm:"primary_key"`
	Locale     string `gorm:"primary_key"`
	Subject    string
	Body       string
	Tags       []Tag `gorm:"many2many:blog_tags;"`
	SharedTags []Tag `gorm:"many2many:shared_blog_tags;ForeignKey:id;References:id"`
	LocaleTags []Tag `gorm:"many2many:locale_blog_tags;ForeignKey:id,locale;References:id"`
}

type Tag struct {
	ID     uint   `gorm:"primary_key"`
	Locale string `gorm:"primary_key"`
	Value  string
	Blogs  []*Blog `gorm:"many2many:blog_tags"`
}

var (
	blogID         = gorm.Col(func(b *Blog) *uint { return &b.ID })
	blogLocale     = gorm.Col(func(b *Blog) *string { return &b.Locale })
	blogTags       = gorm.RelMany(func(b *Blog) *[]Tag { return &b.Tags })
	blogSharedTags = gorm.RelMany(func(b *Blog) *[]Tag { return &b.SharedTags })
	blogLocaleTags = gorm.RelMany(func(b *Blog) *[]Tag { return &b.LocaleTags })
)

func compareTags(tags []Tag, contents []string) bool {
	var tagContents []string
	for _, tag := range tags {
		tagContents = append(tagContents, tag.Value)
	}
	sort.Strings(tagContents)
	sort.Strings(contents)
	return reflect.DeepEqual(tagContents, contents)
}

func TestManyToManyWithMultiPrimaryKeys(t *testing.T) {
	ctx := context.Background()

	if name := DB.Dialector.Name(); name == "sqlite" || name == "sqlserver" {
		t.Skip("skip sqlite, sqlserver due to it doesn't support multiple primary keys with auto increment")
	}

	if name := DB.Dialector.Name(); name == "postgres" || name == "mysql" || name == "gaussdb" {
		stmt := gorm.Statement{DB: DB}
		stmt.Parse(&Blog{})
		stmt.Schema.LookUpField("ID").Unique = true
		stmt.Parse(&Tag{})
		stmt.Schema.LookUpField("ID").Unique = true
		// postgers only allow unique constraint matching given keys
	}

	DB.Migrator().DropTable(&Blog{}, &Tag{}, "blog_tags", "locale_blog_tags", "shared_blog_tags")
	if err := DB.AutoMigrate(&Blog{}, &Tag{}); err != nil {
		t.Fatalf("Failed to auto migrate, got error: %v", err)
	}

	blog := Blog{
		Locale:  "ZH",
		Subject: "subject",
		Body:    "body",
		Tags: []Tag{
			{Locale: "ZH", Value: "tag1"},
			{Locale: "ZH", Value: "tag2"},
		},
	}

	if err := gorm.G[Blog](DB).Save(ctx, &blog); err != nil {
		t.Fatalf("failed to save blog, got error: %v", err)
	}
	if !compareTags(blog.Tags, []string{"tag1", "tag2"}) {
		t.Fatalf("Blog should has two tags")
	}

	// Append
	tag3 := &Tag{Locale: "ZH", Value: "tag3"}
	blogTags.Of(DB, &blog).Append(ctx, tag3)

	if !compareTags(blog.Tags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Blog should has three tags after Append")
	}

	if count, err := blogTags.Of(DB, &blog).Count(ctx); err != nil || count != 3 {
		t.Fatalf("Blog should has 3 tags after Append, got %v", count)
	}

	var tags []Tag
	tags, _ = blogTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Should find 3 tags")
	}

	blog1, _ := gorm.G[Blog](DB).Preload(blogTags.Preload()).Take(ctx)
	if !compareTags(blog1.Tags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Preload many2many relations")
	}

	// Replace
	tag5 := &Tag{Locale: "ZH", Value: "tag5"}
	tag6 := &Tag{Locale: "ZH", Value: "tag6"}
	blogTags.Of(DB, &blog).Replace(ctx, tag5, tag6)
	var tags2 []Tag
	tags2, _ = blogTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags2, []string{"tag5", "tag6"}) {
		t.Fatalf("Should find 2 tags after Replace")
	}

	if count, err := blogTags.Of(DB, &blog).Count(ctx); err != nil || count != 2 {
		t.Fatalf("Blog should has three tags after Replace")
	}

	// Delete
	blogTags.Of(DB, &blog).Delete(ctx, tag5)
	var tags3 []Tag
	tags3, _ = blogTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags3, []string{"tag6"}) {
		t.Fatalf("Should find 1 tags after Delete")
	}

	if count, err := blogTags.Of(DB, &blog).Count(ctx); err != nil || count != 1 {
		t.Fatalf("Blog should has three tags after Delete")
	}

	blogTags.Of(DB, &blog).Delete(ctx, tag3)
	var tags4 []Tag
	tags4, _ = blogTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags4, []string{"tag6"}) {
		t.Fatalf("Tag should not be deleted when Delete with a unrelated tag")
	}

	// Clear
	blogTags.Of(DB, &blog).Clear(ctx)
	if count, err := blogTags.Of(DB, &blog).Count(ctx); err != nil || count != 0 {
		t.Fatalf("All tags should be cleared")
	}
}

func TestManyToManyWithCustomizedForeignKeys(t *testing.T) {
	ctx := context.Background()

	if name := DB.Dialector.Name(); name == "sqlite" || name == "sqlserver" {
		t.Skip("skip sqlite, sqlserver due to it doesn't support multiple primary keys with auto increment")
	}

	if mysqlVersionAtLeast(8, 4) {
		t.Skip("skip mysql 8.4+ due to stricter foreign key requirements for non-unique referenced keys")
	}

	if name := DB.Dialector.Name(); name == "postgres" {
		t.Skip("skip postgres due to it only allow unique constraint matching given keys")
	}
	if name := DB.Dialector.Name(); name == "gaussdb" {
		t.Skip("skip gaussdb due to it only allow unique constraint matching given keys")
	}

	DB.Migrator().DropTable(&Blog{}, &Tag{}, "blog_tags", "locale_blog_tags", "shared_blog_tags")
	if err := DB.AutoMigrate(&Blog{}, &Tag{}); err != nil {
		t.Fatalf("Failed to auto migrate, got error: %v", err)
	}

	blog := Blog{
		Locale:  "ZH",
		Subject: "subject",
		Body:    "body",
		SharedTags: []Tag{
			{Locale: "ZH", Value: "tag1"},
			{Locale: "ZH", Value: "tag2"},
		},
	}
	if err := gorm.G[Blog](DB).Save(ctx, &blog); err != nil {
		t.Fatalf("failed to save blog, got error: %v", err)
	}

	blog2 := Blog{
		ID:     blog.ID,
		Locale: "EN",
	}
	if err := gorm.G[Blog](DB).Create(ctx, &blog2); err != nil {
		t.Fatalf("failed to create blog2, got error: %v", err)
	}

	if !compareTags(blog.SharedTags, []string{"tag1", "tag2"}) {
		t.Fatalf("Blog should has two tags")
	}

	// Append
	tag3 := &Tag{Locale: "ZH", Value: "tag3"}
	blogSharedTags.Of(DB, &blog).Append(ctx, tag3)
	if !compareTags(blog.SharedTags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Blog should has three tags after Append")
	}

	if count, err := blogSharedTags.Of(DB, &blog).Count(ctx); err != nil || count != 3 {
		t.Fatalf("Blog should has three tags after Append")
	}

	if count, err := blogSharedTags.Of(DB, &blog2).Count(ctx); err != nil || count != 3 {
		t.Fatalf("Blog should has three tags after Append")
	}

	var tags []Tag
	tags, _ = blogSharedTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Should find 3 tags")
	}

	tags, _ = blogSharedTags.Of(DB, &blog2).Find(ctx)
	if !compareTags(tags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Should find 3 tags")
	}

	blog1, _ := gorm.G[Blog](DB).Preload(blogSharedTags.Preload()).Take(ctx)
	if !compareTags(blog1.SharedTags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Preload many2many relations")
	}

	tag4 := &Tag{Locale: "ZH", Value: "tag4"}
	blogSharedTags.Of(DB, &blog2).Append(ctx, tag4)

	tags, _ = blogSharedTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags, []string{"tag1", "tag2", "tag3", "tag4"}) {
		t.Fatalf("Should find 3 tags")
	}

	tags, _ = blogSharedTags.Of(DB, &blog2).Find(ctx)
	if !compareTags(tags, []string{"tag1", "tag2", "tag3", "tag4"}) {
		t.Fatalf("Should find 3 tags")
	}

	// Replace
	tag5 := &Tag{Locale: "ZH", Value: "tag5"}
	tag6 := &Tag{Locale: "ZH", Value: "tag6"}
	blogSharedTags.Of(DB, &blog2).Replace(ctx, tag5, tag6)
	var tags2 []Tag
	tags2, _ = blogSharedTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags2, []string{"tag5", "tag6"}) {
		t.Fatalf("Should find 2 tags after Replace")
	}

	tags2, _ = blogSharedTags.Of(DB, &blog2).Find(ctx)
	if !compareTags(tags2, []string{"tag5", "tag6"}) {
		t.Fatalf("Should find 2 tags after Replace")
	}

	if count, err := blogSharedTags.Of(DB, &blog).Count(ctx); err != nil || count != 2 {
		t.Fatalf("Blog should has three tags after Replace")
	}

	// Delete
	blogSharedTags.Of(DB, &blog).Delete(ctx, tag5)
	var tags3 []Tag
	tags3, _ = blogSharedTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags3, []string{"tag6"}) {
		t.Fatalf("Should find 1 tags after Delete")
	}

	if count, err := blogSharedTags.Of(DB, &blog).Count(ctx); err != nil || count != 1 {
		t.Fatalf("Blog should has three tags after Delete")
	}

	blogSharedTags.Of(DB, &blog2).Delete(ctx, tag3)
	var tags4 []Tag
	tags4, _ = blogSharedTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags4, []string{"tag6"}) {
		t.Fatalf("Tag should not be deleted when Delete with a unrelated tag")
	}

	// Clear
	blogSharedTags.Of(DB, &blog2).Clear(ctx)
	if count, err := blogSharedTags.Of(DB, &blog).Count(ctx); err != nil || count != 0 {
		t.Fatalf("All tags should be cleared")
	}
}

func TestManyToManyWithCustomizedForeignKeys2(t *testing.T) {
	ctx := context.Background()

	if name := DB.Dialector.Name(); name == "sqlite" || name == "sqlserver" {
		t.Skip("skip sqlite, sqlserver due to it doesn't support multiple primary keys with auto increment")
	}

	if name := DB.Dialector.Name(); name == "postgres" || name == "mysql" {
		t.Skip("skip postgres due to it only allow unique constraint matching given keys")
	}

	if name := DB.Dialector.Name(); name == "gaussdb" {
		t.Skip("skip gaussdb due to it only allow unique constraint matching given keys")
	}

	DB.Migrator().DropTable(&Blog{}, &Tag{}, "blog_tags", "locale_blog_tags", "shared_blog_tags")
	if err := DB.AutoMigrate(&Blog{}, &Tag{}); err != nil {
		t.Fatalf("Failed to auto migrate, got error: %v", err)
	}

	blog := Blog{
		Locale:  "ZH",
		Subject: "subject",
		Body:    "body",
		LocaleTags: []Tag{
			{Locale: "ZH", Value: "tag1"},
			{Locale: "ZH", Value: "tag2"},
		},
	}
	if err := gorm.G[Blog](DB).Save(ctx, &blog); err != nil {
		t.Fatalf("failed to save blog, got error: %v", err)
	}

	blog2 := Blog{
		ID:     blog.ID,
		Locale: "EN",
	}
	if err := gorm.G[Blog](DB).Create(ctx, &blog2); err != nil {
		t.Fatalf("failed to create blog2, got error: %v", err)
	}

	// Append
	tag3 := &Tag{Locale: "ZH", Value: "tag3"}
	blogLocaleTags.Of(DB, &blog).Append(ctx, tag3)
	if !compareTags(blog.LocaleTags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Blog should has three tags after Append")
	}

	if count, err := blogLocaleTags.Of(DB, &blog).Count(ctx); err != nil || count != 3 {
		t.Fatalf("Blog should has three tags after Append")
	}

	if count, err := blogLocaleTags.Of(DB, &blog2).Count(ctx); err != nil || count != 0 {
		t.Fatalf("EN Blog should has 0 tags after ZH Blog Append")
	}

	var tags []Tag
	tags, _ = blogLocaleTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Should find 3 tags")
	}

	tags, _ = blogLocaleTags.Of(DB, &blog2).Find(ctx)
	if len(tags) != 0 {
		t.Fatalf("Should find 0 tags for EN Blog")
	}

	blog1, _ := gorm.G[Blog](DB).Preload(blogLocaleTags.Preload()).Where(blogLocale.Eq("ZH"), blogID.Eq(blog.ID)).Take(ctx)
	if !compareTags(blog1.LocaleTags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Preload many2many relations")
	}

	tag4 := &Tag{Locale: "ZH", Value: "tag4"}
	blogLocaleTags.Of(DB, &blog2).Append(ctx, tag4)

	tags, _ = blogLocaleTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("Should find 3 tags for EN Blog")
	}

	tags, _ = blogLocaleTags.Of(DB, &blog2).Find(ctx)
	if !compareTags(tags, []string{"tag4"}) {
		t.Fatalf("Should find 1 tags for EN Blog, but got %v", tags)
	}

	// Replace
	tag5 := &Tag{Locale: "ZH", Value: "tag5"}
	tag6 := &Tag{Locale: "ZH", Value: "tag6"}
	blogLocaleTags.Of(DB, &blog2).Replace(ctx, tag5, tag6)

	var tags2 []Tag
	tags2, _ = blogLocaleTags.Of(DB, &blog).Find(ctx)
	if !compareTags(tags2, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("CN Blog's tags should not be changed after EN Blog Replace")
	}

	blog11, _ := gorm.G[Blog](DB).Preload(blogLocaleTags.Preload()).Where(blogID.Eq(blog.ID), blogLocale.Eq(blog.Locale)).First(ctx)
	if !compareTags(blog11.LocaleTags, []string{"tag1", "tag2", "tag3"}) {
		t.Fatalf("CN Blog's tags should not be changed after EN Blog Replace")
	}

	tags2, _ = blogLocaleTags.Of(DB, &blog2).Find(ctx)
	if !compareTags(tags2, []string{"tag5", "tag6"}) {
		t.Fatalf("Should find 2 tags after Replace")
	}

	blog21, _ := gorm.G[Blog](DB).Preload(blogLocaleTags.Preload()).Where(blogID.Eq(blog2.ID), blogLocale.Eq(blog2.Locale)).First(ctx)
	if !compareTags(blog21.LocaleTags, []string{"tag5", "tag6"}) {
		t.Fatalf("EN Blog's tags should be changed after Replace")
	}

	if count, err := blogLocaleTags.Of(DB, &blog).Count(ctx); err != nil || count != 3 {
		t.Fatalf("ZH Blog should has three tags after Replace")
	}

	if count, err := blogLocaleTags.Of(DB, &blog2).Count(ctx); err != nil || count != 2 {
		t.Fatalf("EN Blog should has two tags after Replace")
	}

	// Delete
	blogLocaleTags.Of(DB, &blog).Delete(ctx, tag5)

	if count, err := blogLocaleTags.Of(DB, &blog).Count(ctx); err != nil || count != 3 {
		t.Fatalf("ZH Blog should has three tags after Delete with EN's tag")
	}

	if count, err := blogLocaleTags.Of(DB, &blog2).Count(ctx); err != nil || count != 2 {
		t.Fatalf("EN Blog should has two tags after ZH Blog Delete with EN's tag")
	}

	blogLocaleTags.Of(DB, &blog2).Delete(ctx, tag5)

	if count, err := blogLocaleTags.Of(DB, &blog).Count(ctx); err != nil || count != 3 {
		t.Fatalf("ZH Blog should has three tags after EN Blog Delete with EN's tag")
	}

	if count, err := blogLocaleTags.Of(DB, &blog2).Count(ctx); err != nil || count != 1 {
		t.Fatalf("EN Blog should has 1 tags after EN Blog Delete with EN's tag")
	}

	// Clear
	blogLocaleTags.Of(DB, &blog2).Clear(ctx)
	if count, err := blogLocaleTags.Of(DB, &blog).Count(ctx); err != nil || count != 3 {
		t.Fatalf("ZH Blog's tags should not be cleared when clear EN Blog's tags")
	}

	if count, err := blogLocaleTags.Of(DB, &blog2).Count(ctx); err != nil || count != 0 {
		t.Fatalf("EN Blog's tags should be cleared when clear EN Blog's tags")
	}

	blogLocaleTags.Of(DB, &blog).Clear(ctx)
	if count, err := blogLocaleTags.Of(DB, &blog).Count(ctx); err != nil || count != 0 {
		t.Fatalf("ZH Blog's tags should be cleared when clear ZH Blog's tags")
	}

	if count, err := blogLocaleTags.Of(DB, &blog2).Count(ctx); err != nil || count != 0 {
		t.Fatalf("EN Blog's tags should be cleared")
	}
}

func TestCompositePrimaryKeysAssociations(t *testing.T) {
	ctx := context.Background()

	type Label struct {
		BookID *uint  `gorm:"primarykey"`
		Name   string `gorm:"primarykey"`
		Value  string
	}

	type Book struct {
		ID     int
		Name   string
		Labels []Label
	}

	DB.Migrator().DropTable(&Label{}, &Book{})
	if err := DB.AutoMigrate(&Label{}, &Book{}); err != nil {
		t.Fatalf("failed to migrate, got %v", err)
	}

	book := Book{
		Name: "my book",
		Labels: []Label{
			{Name: "region", Value: "emea"},
		},
	}

	if err := gorm.G[Book](DB).Create(ctx, &book); err != nil {
		t.Fatalf("failed to create book, got error: %v", err)
	}

	labels := gorm.RelMany(func(b *Book) *[]Label { return &b.Labels })
	result, err := gorm.G[Book](DB).Preload(labels.Preload()).Where(gorm.PK[Book](book.ID)).First(ctx)
	if err != nil {
		t.Fatalf("failed to preload, got error %v", err)
	}

	AssertEqual(t, book, result)
}
