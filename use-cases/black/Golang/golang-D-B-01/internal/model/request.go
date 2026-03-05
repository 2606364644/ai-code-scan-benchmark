package model

type ProxyRequest struct {
	OpType    string `json:"op_type" binding:"required"`
	TargetURL string `json:"target_url"`
	CacheKey  string `json:"cache_key"`
	Format    string `json:"format"`
}

type ProxyResponse struct {
	Success  bool   `json:"success"`
	OpType   string `json:"op_type"`
	Data     string `json:"data"`
	Size     int    `json:"size"`
	CacheHit bool   `json:"cache_hit"`
	Message  string `json:"message"`
}

type AssetRequest struct {
	AssetURL    string            `json:"asset_url" binding:"required"`
	AssetType   string            `json:"asset_type"`
	Tags        []string          `json:"tags"`
	Priority    int               `json:"priority"`
	Metadata    map[string]string `json:"metadata"`
}

type AssetResponse struct {
	Success   bool              `json:"success"`
	AssetURL  string            `json:"asset_url"`
	Size      int               `json:"size"`
	CacheKey  string            `json:"cache_key"`
	Metadata  map[string]string `json:"metadata"`
	Message   string            `json:"message"`
}

type BatchItem struct {
	ID        string `json:"id" binding:"required"`
	TargetURL string `json:"target_url" binding:"required"`
	OpType    string `json:"op_type"`
	Priority  int    `json:"priority"`
}

type BatchRequest struct {
	Items       []BatchItem `json:"items" binding:"required"`
	MaxParallel int         `json:"max_parallel"`
	TimeoutSecs int         `json:"timeout_secs"`
}

type BatchItemResult struct {
	ID      string `json:"id"`
	Success bool   `json:"success"`
	Size    int    `json:"size"`
	Error   string `json:"error,omitempty"`
}

type BatchResponse struct {
	Success      bool              `json:"success"`
	TotalCount   int               `json:"total_count"`
	SuccessCount int               `json:"success_count"`
	FailCount    int               `json:"fail_count"`
	Results      []BatchItemResult `json:"results"`
}
