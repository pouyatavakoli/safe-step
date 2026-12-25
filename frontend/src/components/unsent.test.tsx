import { fireEvent, screen } from "@testing-library/react";
import { useState } from "react";
import { hydrateRoot } from "react-dom/client";
import { renderToString } from "react-dom/server";
import { act } from "react";
import { describe, expect, it, vi } from "vitest";
import { show } from "@/test/render";
import { Dialog } from "./Dialog";
import { TextArea } from "./Field";

function Form({ onClose }: { onClose: () => void }) {
  const [text, setText] = useState("");
  return (
    <Dialog title="Write" unsent={text !== ""} onClose={onClose}>
      <TextArea label="Text" value={text} onChange={(event) => setText(event.target.value)} />
    </Dialog>
  );
}
/** Whether the browser would ask before it closes the page. */
const pageAsks = () => !fireEvent(window, new Event("beforeunload", { cancelable: true }));

describe("text that is not sent yet", () => {
  it("does not stand in the way when there is none", async () => {
    const close = vi.fn();
    const { user } = show(<Form onClose={close} />);
    expect(pageAsks()).toBe(false);
    await user.click(screen.getByRole("button", { name: "Close" }));
    expect(close).toHaveBeenCalledOnce();
  });

  it("is only thrown away after a question", async () => {
    const close = vi.fn();
    const { user } = show(<Form onClose={close} />);
    await user.type(screen.getByLabelText("Text"), "Lovely park");
    expect(pageAsks()).toBe(true);
    await user.click(screen.getByRole("button", { name: "Close" }));
    expect(close).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Keep writing" })).toHaveFocus();
    await user.click(screen.getByRole("button", { name: "Keep writing" }));
    expect(screen.getByLabelText("Text")).toHaveValue("Lovely park");

    await user.click(screen.getByRole("button", { name: "Close" }));
    await user.click(screen.getByRole("button", { name: "Throw it away" }));
    expect(close).toHaveBeenCalledOnce();
  });
});

it("keeps text that was typed before the page was ready", async () => {
  function Field() {
    const [text, setText] = useState("");
    return (
      <>
        <TextArea label="Text" value={text} onChange={(event) => setText(event.target.value)} />
        <output>{text}</output>
      </>
    );
  }
  const box = document.body.appendChild(document.createElement("div"));
  box.innerHTML = renderToString(<Field />);
  box.querySelector("textarea")!.value = "Typed early";
  const root = await act(async () => hydrateRoot(box, <Field />));
  expect(box.querySelector("textarea")).toHaveValue("Typed early");
  expect(box.querySelector("output")).toHaveTextContent("Typed early");
  await act(async () => root.unmount());
  box.remove();
});
