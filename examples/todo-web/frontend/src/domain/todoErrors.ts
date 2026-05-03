export type TodoError =
  | { type: "InvalidTodoTitle" }
  | { type: "InvalidTodoId" }
  | { type: "TodoApiUnavailable" };

export function todoErrorMessage(error: TodoError): string {
  switch (error.type) {
    case "InvalidTodoTitle":
      return "Todo title is required.";
    case "InvalidTodoId":
      return "Todo id is invalid.";
    case "TodoApiUnavailable":
      return "Todo API is unavailable.";
  }
}
