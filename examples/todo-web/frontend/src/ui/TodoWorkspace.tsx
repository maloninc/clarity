import type { FormEvent } from "react";
import type { TodoId } from "../domain/todoTypes.js";
import type { TodoItemViewModel } from "./todoViewModels.js";

export type TodoWorkspaceProps = {
  errorMessage: string | null;
  formTitle: string;
  isLoading: boolean;
  isSubmitting: boolean;
  items: TodoItemViewModel[];
  pendingTodoIds: TodoId[];
  onFormTitleChange(title: string): void;
  onSubmit(event: FormEvent<HTMLFormElement>): void;
  onToggleTodo(todoId: TodoId): void;
};

export function TodoWorkspace(props: TodoWorkspaceProps): JSX.Element {
  return (
    <main className="todo-page">
      <form className="todo-form" onSubmit={props.onSubmit}>
        <input
          id="todo-title"
          className="todo-input"
          name="title"
          type="text"
          placeholder="Add a task"
          value={props.formTitle}
          onChange={(event) => props.onFormTitleChange(event.currentTarget.value)}
        />
        <button className="todo-add-button" type="submit" disabled={props.isSubmitting}>
          {props.isSubmitting ? "Adding..." : "Add"}
        </button>
      </form>

      {props.errorMessage ? (
        <p className="error-banner" role="alert">
          {props.errorMessage}
        </p>
      ) : null}

      <section className="task-list-section">
        <h1 className="task-list-title">Task List</h1>

        {props.isLoading ? (
          <p className="task-list-empty">Loading...</p>
        ) : props.items.length === 0 ? (
          <p className="task-list-empty">No tasks yet.</p>
        ) : (
          <ul className="todo-list">
            {props.items.map((item) => (
              <TodoRow
                key={item.id}
                item={item}
                isPending={props.pendingTodoIds.includes(item.id)}
                onToggleTodo={props.onToggleTodo}
              />
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}

type TodoRowProps = {
  item: TodoItemViewModel;
  isPending: boolean;
  onToggleTodo(todoId: TodoId): void;
};

function TodoRow(props: TodoRowProps): JSX.Element {
  return (
    <li className="todo-row">
      <span className={props.item.completed ? "todo-row-title done" : "todo-row-title"}>
        {props.item.title}
      </span>

      <input
        className="todo-row-checkbox"
        type="checkbox"
        checked={props.item.completed}
        disabled={props.item.completed || props.isPending}
        onChange={() => props.onToggleTodo(props.item.id)}
      />
    </li>
  );
}
