package domain
import "time"
type Project struct { ID string; Name, Description string; ArchivedAt *time.Time; CreatedAt, UpdatedAt time.Time }
type Entry struct { ID, ProjectID, ProjectName string; StartedAt, EndedAt time.Time; DurationSeconds int; Source, Note string; CreatedAt, UpdatedAt time.Time }
type Timer struct { ID, ProjectID string; StartedAt time.Time }

type WeeklyDay struct { Date string `json:"date"`; TotalSeconds int `json:"totalSeconds"`; Projects []WeeklyProject `json:"projects"` }
type WeeklyProject struct { ProjectID string `json:"projectId"`; ProjectName string `json:"projectName"`; TotalSeconds int `json:"totalSeconds"` }
type WeeklyReport struct { WeekStart string `json:"weekStart"`; Timezone string `json:"timezone"`; Weeks []WeeklyDay `json:"weeks"` }
