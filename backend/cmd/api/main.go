package main
import("context";"log";"net/http";"os";"github.com/jackc/pgx/v5/pgxpool";"time-tracker/backend/internal/http/handler";"time-tracker/backend/internal/repository/postgres";"time-tracker/backend/internal/service")
func main(){u:=os.Getenv("DATABASE_URL");if u==""{log.Fatal("DATABASE_URL required")};db,e:=pgxpool.New(context.Background(),u);if e!=nil{log.Fatal(e)};defer db.Close();h:=&handler.H{S:&service.Service{R:postgres.New(db)}};addr:=os.Getenv("HTTP_ADDR");if addr==""{addr=":8080"};log.Fatal(http.ListenAndServe(addr,h.Router()))}
