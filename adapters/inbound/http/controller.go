package http

import (
	"encoding/json"
	"fmt"
	"go_mindmap/core/domain"
	"go_mindmap/core/usecases"
	"net/http"
)

type MapHandler struct {
	MAusecase usecases.MapActions
}

type HTTPNode struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	MindmapId string `json:"mindmapId"`
}

type HTTPCollection struct {
	Id            string             `json:"id"`
	Name          string             `json:"name"`
	Nodes         []HTTPNode         `json:"nodes"`
	Relationships []HTTPRelationship `json:"relationships"`
}

type HTTPNodeList struct {
	Nodes []HTTPNode `json:"nodes"`
}

type HTTPRelationshipList struct {
	Relationships []HTTPRelationship `json:"relationships"`
}

type HTTPRelationship struct {
	IdA   string `json:"id_a"`
	IdB   string `json:"id_b"`
	Kind  string `json:"kind"`
	Color string `json:"color"`
	Id    string `json:"id"`
}

type HTTPMindmap struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type HTTPMindmapList struct {
	Mindmaps []HTTPMindmap `json:"mindmaps"`
}

func (f MapHandler) GetNodeById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	mmap, mmap_bool := f.MAusecase.GetNodeByID(id)

	if !mmap_bool {
		http.Error(w, "Keine Node gefunden mit der ID", http.StatusNotFound)
		return
	}
	httpMM := HTTPNode{
		Id:   mmap.Id,
		Name: mmap.Name,
	}
	barrayID, err := json.Marshal(httpMM)

	if err != nil {
		http.Error(w, "something went wrong", 500)
		return
	}
	w.Write(barrayID)
}

func (f MapHandler) CreateNode(w http.ResponseWriter, r *http.Request) {
	var newNode HTTPNode
	err := json.NewDecoder(r.Body).Decode(&newNode)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "JSON nicht entschlüsselt bekommen", http.StatusBadRequest)
		return
	}
	fmt.Println(newNode.Name)
	mindmapId := newNode.MindmapId
	node := domain.Node{Id: newNode.Id, Name: newNode.Name}
	mindmap := domain.Mindmap{Id: mindmapId, Name: "solve_later"}
	err = f.MAusecase.SaveNode(node, mindmap)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Couldn't save new node from controller", http.StatusBadRequest)
		return
	}
}

func (f MapHandler) GetNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := f.MAusecase.GetNodes()

	if err != nil {
		fmt.Println("kaputt aus GetNodes Http")
		http.Error(w, "could not fetch nodes", http.StatusInternalServerError)
		return
	}

	var httpNodes []HTTPNode
	for _, n := range nodes {
		httpNodes = append(httpNodes, HTTPNode{Id: n.Id, Name: n.Name})
	}

	response := HTTPNodeList{Nodes: httpNodes}
	payload, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "99 Problems", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}

func (f MapHandler) GetMindmapById(w http.ResponseWriter, r *http.Request) {
	collId := r.PathValue("id")
	coll, err := f.MAusecase.GetAll(collId)
	if err != nil {
		fmt.Printf("Error fetching all db entries %s", err)
		http.Error(w, "GetAll fehlgeschlagen im controller", http.StatusInternalServerError)
	}
	var listNodes []HTTPNode
	for id, content := range coll.Nodes {
		listNodes = append(listNodes, HTTPNode{Id: id, Name: content.Name})
	}
	var listRels []HTTPRelationship
	for _, content := range coll.Relationships {
		listRels = append(listRels, HTTPRelationship{IdA: content.IdA, IdB: content.IdB, Kind: content.Kind, Color: content.Color, Id: content.Id})
	}

	payload, err := json.Marshal(HTTPCollection{collId, "", listNodes, listRels})
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Marshaling schlug fehl", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}

func (f MapHandler) ShowWaiting(w http.ResponseWriter, r *http.Request) {
	msg := "Hier noch nix im Frontend"

	barrayMsg := []byte(msg)
	w.Write(barrayMsg)
}

func (f MapHandler) ConnectNodes(w http.ResponseWriter, r *http.Request) {
	var newRelationship HTTPRelationship

	err := json.NewDecoder(r.Body).Decode(&newRelationship)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "JSON nicht entschlüsselt bekommen", http.StatusBadRequest)
		return
	}
	err = f.MAusecase.ConnectNodes(newRelationship.IdA, newRelationship.IdB, newRelationship.Kind, newRelationship.Color)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Connection failed between nodes", http.StatusInternalServerError)
		return
	}
}

func (f MapHandler) GetMindmaps(w http.ResponseWriter, r *http.Request) {
	mindmaps, err := f.MAusecase.GetMindmaps()
	if err != nil {
		fmt.Println("GetMindmaps failed:", err)
		http.Error(w, "could not fetch mindmaps", http.StatusInternalServerError)
		return
	}
	var httpMindmaps []HTTPMindmap
	for _, m := range mindmaps {
		httpMindmaps = append(httpMindmaps, HTTPMindmap{Id: m.Id, Name: m.Name})
	}
	payload, err := json.Marshal(httpMindmaps)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Marshaling schlug fehl", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)

}
func (f MapHandler) CreateMindmap(w http.ResponseWriter, r *http.Request) {
	var newMindmap HTTPMindmap
	err := json.NewDecoder(r.Body).Decode(&newMindmap)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "JSON nicht entschlüsselt bekommen", http.StatusBadRequest)
		return
	}
	fmt.Println(newMindmap.Name)
	mindmapId := newMindmap.Id
	// node := domain.Node{Id: newMindmap.Id, Name: newMindmap.Name}
	mindmap := domain.Mindmap{Id: mindmapId, Name: newMindmap.Name}
	err = f.MAusecase.SaveMindmap(mindmap)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Couldn't save new node from controller", http.StatusBadRequest)
		return
	}
}
