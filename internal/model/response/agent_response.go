package response

type RegisterAgent struct {
	AgentID             string `json:"agent_id"`
	PollPath            string `json:"poll_path"`
	PollIntervalSeconds int64  `json:"poll_interval_seconds"`
}
