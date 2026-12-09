package db

import (
	"context"
	"errors"
	"fmt"
	"go_mindmap/core/domain"

	_ "github.com/mattn/go-sqlite3"
	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
)

type Neo4jAdapter struct {
	Driver neo4j.Driver
}

func SetupDriver(uri, username, password string) (neo4j.Driver, error) {
	driver, err := neo4j.NewDriver(uri, neo4j.BasicAuth(username, password, ""))
	if err != nil {

		return nil, err
	}

	ctx := context.Background()
	err = driver.VerifyConnectivity(ctx)
	if err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected to Neo4j!")
	return driver, nil
}

func (f Neo4jAdapter) NodeToNeo(ctx context.Context, node domain.Node, mindmap domain.Mindmap) error {
	session := f.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {

		query := "MATCH (m:Mindmap {mindmapId: $mindmapId}) CREATE (t:Node {name: $name, id: $id})-[:BELONGS_TO]->(m) RETURN t"
		params := map[string]any{"name": node.Name, "id": node.Id, "mindmapId": mindmap.Id}

		result, err := tx.Run(ctx, query, params)
		if err != nil {
			return nil, err
		}

		res, err := result.Collect(ctx)

		if len(res) == 0 {
			return nil, errors.New("Did not find any mindmaps to connect new node to")
		}

		return res, err
	})

	return err
}

func (f Neo4jAdapter) NodesFromNeo(ctx context.Context) ([]domain.Node, error) {
	query := "MATCH (n) RETURN (n)"
	raw, err := neo4j.ExecuteQuery(ctx, f.Driver, query, map[string]any{}, neo4j.EagerResultTransformer, neo4j.ExecuteQueryWithDatabase("neo4j"))

	if err != nil {
		return nil, err
	}

	var nodes []domain.Node
	for _, record := range raw.Records {

		neoNode, ok := record.Values[0].(neo4j.Node)
		if !ok {
			err := errors.New("98 Problems")
			fmt.Println("could not cast record to neo4j.Node, skipping")
			return nil, err
		}

		name, ok := neoNode.Props["name"].(string)
		if !ok {
			err := errors.New("Problem beim Type-Casting von node property zu string aufgetreten.")
			return nil, err
		}

		nodes = append(nodes, domain.Node{
			Id:   neoNode.ElementId,
			Name: name,
		})
	}

	return nodes, nil
}

func (f Neo4jAdapter) ConnectNodes(ctx context.Context, IdA string, IdB string, kind string, color string, id string) error {
	session := f.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
		MATCH (a:Node {id: $IdA}), (b:Node {id: $IdB})
		CREATE (a)-[r:COLOR_CONNECTED {kind:$kind, color:$color, id:$id}]->(b)
		`

		params := map[string]any{"IdA": IdA, "IdB": IdB, "kind": kind, "color": color, "id": id}

		result, err := tx.Run(ctx, query, params)
		if err != nil {
			return nil, err
		}
		return result.Collect(ctx)

	})
	return err
}

func (f Neo4jAdapter) GetAll(ctx context.Context, mindmapId string) (domain.Collection, error) {
	query := "MATCH (a:Node)-[:BELONGS_TO]->(:Mindmap{mindmapId:$mindmapId}) OPTIONAL MATCH (a:Node)-[r]->(b:Node)  RETURN a, r, b"
	params := map[string]any{"mindmapId": mindmapId}
	raw, err := neo4j.ExecuteQuery(ctx, f.Driver, query, params, neo4j.EagerResultTransformer, neo4j.ExecuteQueryWithDatabase("neo4j"))

	var coll domain.Collection
	coll.Nodes = make(map[string]domain.Node)
	// fmt.Println(coll)

	if err != nil {
		return coll, err
	}

	for _, record := range raw.Records {
		aRaw, exists := record.Get("a")
		if !exists {
			return coll, errors.New("got result without valid node - should not happen")
		}
		a, ok := aRaw.(neo4j.Node)
		if !ok {
			return coll, errors.New("type casting zur Node schlug fehl - should not happen")
		}
		aId, ok := a.Props["id"].(string)
		if !ok {
			return coll, errors.New("type casting Id of node A failed -snh")
		}
		aName, ok := a.Props["name"].(string)
		if !ok {
			return coll, errors.New("type casting name of node failed -snh")
		}
		coll.Nodes[aId] = domain.Node{Id: aId, Name: aName}
		rRaw, exists := record.Get("r")
		if !exists || rRaw == nil {
			continue
		}
		bRaw, exists := record.Get("b")
		if !exists || bRaw == nil {
			continue
		}
		b, ok := bRaw.(neo4j.Node)
		if !ok {
			return coll, errors.New("B - type casting zur Node schlug fehl - should not happen")
		}
		bId, ok := b.Props["id"].(string)
		if !ok {
			return coll, errors.New("type casting Id of node B failed -snh")
		}
		r, ok := rRaw.(neo4j.Relationship)
		if !ok {
			return coll, errors.New("type casting zum Relationship schlug fehl - should not happen")
		}
		rKind, ok := r.Props["kind"].(string)
		if !ok {
			return coll, errors.New("kind not found in relationship - snh")
		}
		rColor, ok := r.Props["color"].(string)
		if !ok {
			return coll, errors.New("did not find relationship color - snh")
		}
		rId, ok := r.Props["id"].(string)
		if !ok {
			return coll, errors.New("id not found in relationship - snh")
		}
		coll.Relationships = append(coll.Relationships, domain.Relationship{IdA: aId, IdB: bId, Kind: rKind, Color: rColor, Id: rId})
	}
	return coll, nil
}

func (f Neo4jAdapter) MindmapsFromNeo(ctx context.Context) ([]domain.Mindmap, error) {
	query := "MATCH (m:Mindmap) return m.mindmapId, m.name"
	params := map[string]any{}
	raw, err := neo4j.ExecuteQuery(ctx, f.Driver, query, params, neo4j.EagerResultTransformer, neo4j.ExecuteQueryWithDatabase("neo4j"))

	if err != nil {
		return nil, err
	}
	mindmaps := make([]domain.Mindmap, 0, len(raw.Records))
	for _, record := range raw.Records {
		mindmapId, isNil, err := neo4j.GetRecordValue[string](record, "m.mindmapId")
		if err != nil {
			return nil, err
		}
		if isNil {
			return nil, errors.New("no mindmapId on record")
		}
		mindmapName, isNil, err := neo4j.GetRecordValue[string](record, "m.name")
		if err != nil {
			return nil, err
		}
		if isNil {
			return nil, errors.New("no mindmapName on record")
		}
		mindmaps = append(mindmaps, domain.Mindmap{Id: mindmapId, Name: mindmapName})
	}

	return mindmaps, nil
}

func (f Neo4jAdapter) MindmapToNeo(ctx context.Context, mindmap domain.Mindmap) error {
	session := f.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {

		query := "CREATE (t:Mindmap {mindmapId: $id, name: $name})"
		params := map[string]any{"name": mindmap.Name, "id": mindmap.Id}

		result, err := tx.Run(ctx, query, params)
		if err != nil {
			return nil, err
		}

		return result.Collect(ctx)
	})

	return err
}

func (f Neo4jAdapter) CountMindmaps(ctx context.Context) (int64, error) {
	session := f.Driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	query := "MATCH (m:Mindmap) RETURN count(m) AS c"
	params := map[string]any{}
	raw, err := neo4j.ExecuteQuery(ctx, f.Driver, query, params, neo4j.EagerResultTransformer, neo4j.ExecuteQueryWithDatabase("neo4j"))

	if err != nil {
		return 0, errors.New("Error while counting mindmaps")
	}
	var result int64
	for _, record := range raw.Records {
		res, isNil, err := neo4j.GetRecordValue[int64](record, "m.mindmapId")
		if err != nil {
			return 0, err
		}
		if isNil {
			return 0, nil
		}
		result = res
	}

	return result, nil
}
