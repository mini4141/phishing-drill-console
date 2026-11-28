package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const orgPK = "ORG#1"

// Store is the single-table DynamoDB access layer. Items keep their payload as JSON in "data".
type Store struct {
	db    *dynamodb.Client
	table string
}

// New builds a Store using the default AWS config (endpoint overrides come from AWS_ENDPOINT_URL_DYNAMODB).
func New(ctx context.Context, table string) (*Store, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	s := &Store{db: dynamodb.NewFromConfig(cfg), table: table}
	if os.Getenv("DDB_AUTOCREATE") == "1" {
		if err := s.ensureTable(ctx); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) ensureTable(ctx context.Context) error {
	_, err := s.db.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: &s.table})
	var nf *types.ResourceNotFoundException
	if err == nil || !errors.As(err, &nf) {
		return err
	}
	str := func(n string) types.AttributeDefinition {
		return types.AttributeDefinition{AttributeName: aws.String(n), AttributeType: types.ScalarAttributeTypeS}
	}
	key := func(n string, t types.KeyType) types.KeySchemaElement {
		return types.KeySchemaElement{AttributeName: aws.String(n), KeyType: t}
	}
	_, err = s.db.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:            &s.table,
		BillingMode:          types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{str("PK"), str("SK"), str("GSI1PK"), str("GSI1SK")},
		KeySchema:            []types.KeySchemaElement{key("PK", types.KeyTypeHash), key("SK", types.KeyTypeRange)},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{{
			IndexName:  aws.String("GSI1"),
			KeySchema:  []types.KeySchemaElement{key("GSI1PK", types.KeyTypeHash), key("GSI1SK", types.KeyTypeRange)},
			Projection: &types.Projection{ProjectionType: types.ProjectionTypeAll},
		}},
	})
	return err
}

func now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") }

// Now returns the current time in the sortable timestamp format used for events.
func Now() string { return now() }

func (s *Store) put(ctx context.Context, pk, sk, gsiPK, gsiSK string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	item := map[string]types.AttributeValue{
		"PK":   &types.AttributeValueMemberS{Value: pk},
		"SK":   &types.AttributeValueMemberS{Value: sk},
		"data": &types.AttributeValueMemberS{Value: string(b)},
	}
	if gsiPK != "" {
		item["GSI1PK"] = &types.AttributeValueMemberS{Value: gsiPK}
		item["GSI1SK"] = &types.AttributeValueMemberS{Value: gsiSK}
	}
	_, err = s.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: &s.table, Item: item})
	return err
}

func decode[T any](item map[string]types.AttributeValue) (T, error) {
	var v T
	d, ok := item["data"].(*types.AttributeValueMemberS)
	if !ok {
		return v, errors.New("item has no data")
	}
	return v, json.Unmarshal([]byte(d.Value), &v)
}

func get[T any](ctx context.Context, s *Store, pk, sk string) (*T, error) {
	out, err := s.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      &s.table,
		ConsistentRead: aws.Bool(true),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil || out.Item == nil {
		return nil, err
	}
	v, err := decode[T](out.Item)
	return &v, err
}

func list[T any](ctx context.Context, s *Store, pk, prefix, index string) ([]T, error) {
	pkName, skName := "PK", "SK"
	if index != "" {
		pkName, skName = "GSI1PK", "GSI1SK"
	}
	in := &dynamodb.QueryInput{
		TableName:                 &s.table,
		KeyConditionExpression:    aws.String("#p = :p AND begins_with(#s, :s)"),
		ExpressionAttributeNames:  map[string]string{"#p": pkName, "#s": skName},
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": &types.AttributeValueMemberS{Value: pk}, ":s": &types.AttributeValueMemberS{Value: prefix}},
	}
	if index != "" {
		in.IndexName = aws.String(index)
	} else {
		in.ConsistentRead = aws.Bool(true)
	}
	if prefix == "" { // begins_with needs a non-empty operand
		in.KeyConditionExpression = aws.String("#p = :p")
		delete(in.ExpressionAttributeNames, "#s")
		delete(in.ExpressionAttributeValues, ":s")
	}
	var res []T
	p := dynamodb.NewQueryPaginator(s.db, in)
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, it := range page.Items {
			v, err := decode[T](it)
			if err != nil {
				return nil, err
			}
			res = append(res, v)
		}
	}
	return res, nil
}

// --- employees ---

func (s *Store) PutEmployee(ctx context.Context, e Employee) error {
	return s.put(ctx, orgPK, "EMP#"+e.ID, "", "", e)
}

func (s *Store) ListEmployees(ctx context.Context) ([]Employee, error) {
	return list[Employee](ctx, s, orgPK, "EMP#", "")
}

func (s *Store) GetEmployee(ctx context.Context, id string) (*Employee, error) {
	return get[Employee](ctx, s, orgPK, "EMP#"+id)
}

// --- templates ---

func (s *Store) PutTemplate(ctx context.Context, t Template) error {
	return s.put(ctx, orgPK, "TPL#"+t.ID, "", "", t)
}

func (s *Store) ListTemplates(ctx context.Context) ([]Template, error) {
	return list[Template](ctx, s, orgPK, "TPL#", "")
}

func (s *Store) GetTemplate(ctx context.Context, id string) (*Template, error) {
	return get[Template](ctx, s, orgPK, "TPL#"+id)
}

// --- campaigns ---

func (s *Store) PutCampaign(ctx context.Context, c Campaign) error {
	return s.put(ctx, orgPK, "CMP#"+c.ID, "", "", c)
}

func (s *Store) GetCampaign(ctx context.Context, id string) (*Campaign, error) {
	return get[Campaign](ctx, s, orgPK, "CMP#"+id)
}

func (s *Store) ListCampaigns(ctx context.Context) ([]Campaign, error) {
	cs, err := list[Campaign](ctx, s, orgPK, "CMP#", "")
	sort.Slice(cs, func(i, j int) bool { return cs[i].CreatedAt < cs[j].CreatedAt })
	return cs, err
}

// --- recipients ---

func (s *Store) PutRecipient(ctx context.Context, r Recipient) error {
	return s.put(ctx, "CMP#"+r.CampaignID, "RCP#"+r.EmployeeID, "", "", r)
}

func (s *Store) GetRecipient(ctx context.Context, campaignID, empID string) (*Recipient, error) {
	return get[Recipient](ctx, s, "CMP#"+campaignID, "RCP#"+empID)
}

func (s *Store) ListRecipients(ctx context.Context, campaignID string) ([]Recipient, error) {
	return list[Recipient](ctx, s, "CMP#"+campaignID, "RCP#", "")
}

// --- events ---

// PutEvent stores an event under its campaign and indexes it by employee on GSI1.
func (s *Store) PutEvent(ctx context.Context, e Event) error {
	if e.TS == "" {
		e.TS = now()
	}
	sk := "EVT#" + e.TS + "#" + e.EmployeeID + "#" + e.Kind
	return s.put(ctx, "CMP#"+e.CampaignID, sk, "EMP#"+e.EmployeeID, e.TS+"#"+e.Kind, e)
}

func (s *Store) ListEvents(ctx context.Context, campaignID string) ([]Event, error) {
	return list[Event](ctx, s, "CMP#"+campaignID, "EVT#", "")
}

func (s *Store) ListEmployeeEvents(ctx context.Context, empID string) ([]Event, error) {
	return list[Event](ctx, s, "EMP#"+empID, "", "GSI1")
}

// --- lessons ---

func (s *Store) PutLesson(ctx context.Context, l Lesson) error {
	return s.put(ctx, "EMP#"+l.EmployeeID, "LESSON#"+l.ID, "", "", l)
}

func (s *Store) ListLessons(ctx context.Context, empID string) ([]Lesson, error) {
	return list[Lesson](ctx, s, "EMP#"+empID, "LESSON#", "")
}

// Slug lowercases and replaces non-alphanumerics with dashes (used for stable IDs).
func Slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
