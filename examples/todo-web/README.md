# todo-web

`todo-web` is a paired Clarity example with:

- `_design/frontend/` and `_design/backend/` for the Clarity source
- `frontend/` for the React + TypeScript + Vite implementation
- `backend/` for the Go implementation

## Start Backend

```bash
cd backend
go run .
```

The backend listens on `http://127.0.0.1:8080`.

## Start Frontend

```bash
cd frontend
npm_config_cache=.npm-cache npm install
npm run dev
```

The frontend dev server listens on `http://127.0.0.1:5173`.
It is implemented with React and Vite.

## Notes

- The frontend now loads the todo list on initial page load.
- The frontend uses React components and local hook-based UI state.
- The backend allows CORS from the local Vite dev origins only.
- Production deployment concerns such as authentication, stronger CORS policy, and asset bundling strategy are intentionally out of scope for this example.
