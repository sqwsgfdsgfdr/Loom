package server

import "net/http"

type createWorkspaceRequest struct {
	Name       string `json:"name"`
	BaseBranch string `json:"baseBranch"`
	Goal       string `json:"goal"`
}

func (s *Server) handleListWorkspaces(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	workspaces, err := s.svc.ListWorkspaces(r.Context(), projectID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeData(w, http.StatusOK, workspaces)
}

func (s *Server) handleCreateWorkspace(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")

	var req createWorkspaceRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeServiceError(w, err)
		return
	}

	ws, err := s.svc.CreateWorkspace(r.Context(), projectID, req.Name, req.BaseBranch, req.Goal)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeData(w, http.StatusCreated, ws)
}

func (s *Server) handleDeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.PathValue("id")
	force := r.URL.Query().Get("force") == "true"

	if err := s.svc.DeleteWorkspace(r.Context(), workspaceID, force); err != nil {
		writeServiceError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]bool{"deleted": true})
}
