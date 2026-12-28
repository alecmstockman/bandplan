console.log("chat-websocket.js loaded");

let reconnectAttempts = 0;
let reconnectTimer = null;
let shouldReconnect = true;

function formatMessageTime(createdAt, timeZone) {
	const date = new Date(createdAt);

	if (Number.isNaN(date.getTime())) {
		console.error("Invalid message timestamp:", createdAt);
		return "";
	}

	const options = {
		hour: "numeric",
		minute: "2-digit",
		hour12: true,
	};

	if (timeZone) {
		options.timeZone = timeZone;
	}

	return date.toLocaleTimeString([], options);
}

function setChatFormConnected(isConnected) {
	console.log("setChatFormConnected")

    const input = document.getElementById("message-input");
    const button = document.querySelector(
        "#message-form button[type='submit']",
    );

    if (input) {
        input.disabled = !isConnected;
        input.placeholder = isConnected
            ?"Type a message"
            : "Reconnecting...";
    }

    if (button) {
        button.disabled = !isConnected;
    }
}

function createDefaultProfileImage(className) {
	const namespace = "http://www.w3.org/2000/svg";
	const picture = document.createElementNS(namespace, "svg");
	picture.setAttribute("viewBox", "-4 -4 32 32");
	picture.setAttribute("fill", "none");
	picture.setAttribute("stroke", "currentColor");
	picture.setAttribute("stroke-width", "2");
	picture.setAttribute("stroke-linecap", "round");
	picture.setAttribute("stroke-linejoin", "round");
	picture.setAttribute("class", `default-profile-image ${className}`);
	picture.setAttribute("aria-hidden", "true");

	const shoulders = document.createElementNS(namespace, "path");
	shoulders.setAttribute("d", "M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2");

	const head = document.createElementNS(namespace, "circle");
	head.setAttribute("cx", "12");
	head.setAttribute("cy", "7");
	head.setAttribute("r", "4");

	picture.appendChild(shoulders);
	picture.appendChild(head);

	return picture;
}

function createMessageReplyPreview(message) {
	if (!message.reply_to_message_id) {
		return null;
	}

	const preview = document.createElement("button");
	preview.className = "message-reply-preview";
	preview.type = "button";
	preview.dataset.replyToMessageId = message.reply_to_message_id;

	const sender = document.createElement("span");
	sender.className = "message-reply-sender";
	sender.textContent = message.reply_to_user_name || "";

	const body = document.createElement("span");
	body.className = "message-reply-body";
	body.textContent = message.reply_to_body || "";

	preview.append(sender, body);
	return preview;
}

function appendOwnMessage(messagesElement, message) {
	console.log("appendOwnMessage");

	const listItem = document.createElement("li");

	listItem.className = "message message-own";
	listItem.dataset.messageId = message.message_id;
	listItem.dataset.senderName = message.user_name;

	const body = document.createElement("div");
	body.className = "message-body";

	const text = document.createElement("span");
	text.className = "message-text";
    appendTextWithLinks(text, message.body);

	const footer = document.createElement("div");
	footer.className = "message-body-footer";
	footer.textContent = formatMessageTime(
		message.created_at,
		messagesElement.dataset.timeZone,
	);

	const messageReactions = document.createElement("div");
	messageReactions.className = "chat-reactions-own";
	messageReactions.id = `message-reactions-${message.message_id}`;

	const replyPreview = createMessageReplyPreview(message);
	if (replyPreview) {
		body.appendChild(replyPreview);
	}
	body.appendChild(text);
	body.appendChild(footer);
	body.appendChild(messageReactions)
	listItem.appendChild(body);

	configureSingleMessagePressHandler(listItem);

	messagesElement.appendChild(listItem);
}

function appendOtherMessage(messagesElement, message) {
	console.log("appendOtherMessage");

	const listItem = document.createElement("li");

	listItem.className = "message test-message-other";
	listItem.dataset.messageId = message.message_id;
	listItem.dataset.senderName = message.user_name;

	const pictureBox = document.createElement("div");
	pictureBox.className = "test-message-sender-pic-box";

	let picture;
	if (message.profile_image_path) {
		picture = document.createElement("img");
		picture.className = "test-message-sender-pic";
		picture.src = message.profile_image_path + "/small.webp";
		picture.alt = "";
	} else {
		picture = createDefaultProfileImage("test-message-sender-pic");
	}

	pictureBox.appendChild(picture);

	const content = document.createElement("div");
	content.className = "test-message-content";

	const header = document.createElement("div");
	header.className = "message-header";
	header.textContent = message.user_name;

	const body = document.createElement("div");
	body.className = "message-body-other";

	const text = document.createElement("span");
	text.className = "message-text";
    appendTextWithLinks(text, message.body);

	const footer = document.createElement("div");
	footer.className = "message-body-footer";
	footer.textContent = formatMessageTime(
		message.created_at,
		messagesElement.dataset.timeZone,
	);

	const messageReactions = document.createElement("div");
	messageReactions.className = "chat-reactions-other";
	messageReactions.id = `message-reactions-${message.message_id}`

	const replyPreview = createMessageReplyPreview(message);
	if (replyPreview) {
		body.appendChild(replyPreview);
	}
	body.appendChild(text);
	body.appendChild(footer);
	body.appendChild(messageReactions)

	content.appendChild(header);
	content.appendChild(body);

	listItem.appendChild(pictureBox);
	listItem.appendChild(content);

	configureSingleMessagePressHandler(listItem);

	messagesElement.appendChild(listItem);
}

function appendMessageReaction(event) {
	console.log("appendMessageReaction")

	if (event.detail.failed) {
        console.error(
            "Unable to save reaction:",
            event.detail.xhr.status,
            event.detail.xhr.responseText
        );
        return;
    }

	const button = event.target.closest(".chat-emoji[data-reaction]");
	if (!button) {
		console.log("- No button")
		return;
	}

	const messageID = document.getElementById("reaction-message-id")?.value;
	if (!messageID) {
		return;
	}

	const message = document.querySelector(
		`.message[data-message-id="${CSS.escape(messageID)}"]`,
	);

	if (!message) {
		console.error("Unable to find message:", messageID);
		return;
	}

	const isOwnMessage = message.classList.contains("message-own");
		const reactionClass = isOwnMessage
			? "chat-reactions-own"
			: "chat-reactions-other";

	const messageBody = message.querySelector(
		isOwnMessage ? ".message-body" : ".message-body-other",
	);

	if (!messageBody) {
		return;
	}

	let reactionSummary = messageBody.querySelector(`.${reactionClass}`);

	if (!reactionSummary) {
		reactionSummary = document.createElement("div");
		reactionSummary.className = reactionClass;
		messageBody.appendChild(reactionSummary);
	}

	const reactionBadge = document.createElement("div");
	reactionBadge.className = "chat-reaction";
	reactionBadge.textContent = button.textContent.trim();
	// reactionSummary.appendChild(reactionBadge);
}

function handleIncomingMessage(event) {
	console.log("handleIncomingMessage")
	let message;

	try {
		message = JSON.parse(event.data);
	} catch (error) {
		console.error("Unable to parse WebSocket message:", error);
		return;
	}

	if (message.type !== "chat_message") {
		return;
	}

	const messagesElement = document.getElementById("messages");

	if (!messagesElement) {
		return;
	}

	if (message.chat_id !== messagesElement.dataset.chatId) {
		return;
	}

	const currentUserId = messagesElement.dataset.currentUserId;

	if (message.user_id === currentUserId) {
		appendOwnMessage(messagesElement, message);
	} else {
		appendOtherMessage(messagesElement, message);
	}

  messagesElement.scrollTop = messagesElement.scrollHeight;

  markVisibleChatRead()
}

function markVisibleChatRead() {
  const messages = document.getElementById("messages");
  const chatID = messages?.dataset.chatId;
  const messageID = messages?.lastElementChild?.dataset.messageId;
  const socket = window.chatSocket;

  if (document.visibilityState !== "visible" || !chatID || !messageID || socket?.readyState !== WebSocket.OPEN) {
    return;
  }

  socket.send(JSON.stringify({
    type: "chat_read",
    chat_id: chatID,
    message_id: messageID,
  }));
}

function connectChatWebSocket() {
	console.log("\nconnectChatWebSocket")
    setChatFormConnected(false);

	const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
	const socketURL = `${protocol}//${window.location.host}/ws/chat`;
	const socket = new WebSocket(socketURL);

	socket.addEventListener("open", () => {
		console.log("Chat WebSocket connected");

    reconnectAttempts = 0;

    if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
    }

    setChatFormConnected(true);

    markVisibleChatRead();
	});

	socket.addEventListener("message", handleIncomingMessage);

	socket.addEventListener("close", (event) => {
		console.log("Chat WebSocket disconnected:", event.code);

        setChatFormConnected(false);

        if (shouldReconnect) {
            scheduleReconnect();
        }
	});

	socket.addEventListener("error", (error) => {
		console.error("Chat WebSocket error:", error);
	});

	return socket;
}

function handleMessageFormSubmit(event) {
	console.log("handleMessageFormSubmit")
	const form = event.target;

	if (!(form instanceof HTMLFormElement) || form.id !== "message-form") {
		return;
	}

	event.preventDefault();

	const input = form.querySelector("#message-input");

	if (!input) {
		return;
	}

	// const body = input.value.trim();
	const body = input.textContent.trim();
	const chatID = form.dataset.chatId;
	const mentionedUserIDs = [
		...new Set(
			Array.from(
				input.querySelectorAll(".user-tag[data-user-id]"),
				(tag) => tag.dataset.userId,
			).filter(Boolean),
		),
	];

	if (!body) {
		return;
	}

	if (
		!window.chatSocket ||
		window.chatSocket.readyState !== WebSocket.OPEN
	) {
		console.error("Chat WebSocket is not connected");
		return;
	}

	const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
	const replyToMessageID = form.dataset.replyToMessageId || "";

	window.chatSocket.send(
		JSON.stringify({
			type: "chat_message",
			time_zone: timezone,
			chat_id: chatID,
			body: body,
			reply_to_message_id: replyToMessageID,
			mentioned_user_ids: mentionedUserIDs,
		}),
	);

	form.reset();
	input.textContent = "";
	clearReplyComposer();
	input.focus();
}

function scheduleReconnect() {
	console.log("scheduleReconnect")
    if (reconnectTimer) {
        return;
    }

    const delay = Math.min(
        1000 * Math.pow(2, reconnectAttempts),
        30000,
    );

    reconnectAttempts++;

    console.log(`Reconnecting in ${delay}ms`);

    reconnectTimer = setTimeout(() => {
        reconnectTimer = null;

        window.chatSocket = connectChatWebSocket();
    }, delay);
}

if (
	!window.chatSocket ||
	window.chatSocket.readyState === WebSocket.CLOSED
) {
	window.chatSocket = connectChatWebSocket();
}

window.addEventListener("beforeunload", () => {
	shouldReconnect = false;

	if (reconnectTimer) {
		clearTimeout(reconnectTimer);
		reconnectTimer = null;
	}

	if (window.chatSocket) {
		window.chatSocket.close(1000, "Page unloading");
	}
});

function scrollMessagesToBottom() {
	// console.log("scrollMessagesToBottom")
	const messagesElement = document.getElementById("messages");

	if (!messagesElement) {
		return;
	}

	messagesElement.scrollTop = messagesElement.scrollHeight;
}

function escapeRegularExpression(text) {
	return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function getChatMemberDisplayNames() {
	return [
		...new Set(
			Array.from(
				document.querySelectorAll(".chat-member[data-display-name]"),
				(element) => element.dataset.displayName?.trim(),
			).filter(Boolean),
		),
	].sort((first, second) => second.length - first.length);
}

function appendTextWithMentions(container, text) {
	const displayNames = getChatMemberDisplayNames();

	if (displayNames.length === 0) {
		container.appendChild(document.createTextNode(text));
		return;
	}

	const namesPattern = displayNames
		.map(escapeRegularExpression)
		.join("|");
	const mentionPattern = new RegExp(
		`(^|\\s)(@(?:${namesPattern}))(?=$|\\s|[.,!?;:()[\\]{}'"…])`,
		"gi",
	);
	let textIndex = 0;
	let match;

	while ((match = mentionPattern.exec(text)) !== null) {
		const mentionStart = match.index + match[1].length;

		container.appendChild(
			document.createTextNode(text.slice(textIndex, mentionStart)),
		);

		const mention = document.createElement("span");
		mention.className = "message-user-tag";
		mention.textContent = match[2];
		container.appendChild(mention);

		textIndex = mentionPattern.lastIndex;
	}

	container.appendChild(
		document.createTextNode(text.slice(textIndex)),
	);
}

function appendTextWithLinks(container, text) {
	// console.log("appendTextWithLinks")

	const urlPattern = /(https?:\/\/[^\s]+)/g;
	const parts = text.split(urlPattern);

	for (const part of parts) {
		if (urlPattern.test(part)) {
			const link = document.createElement("a");

			link.href = part;
			link.textContent = part;
			if (link.origin !== window.location.origin) {
				link.target = "_blank";
				link.rel = "noopener noreferrer";
			}

			container.appendChild(link);
		} else {
			appendTextWithMentions(container, part);
		}

		urlPattern.lastIndex = 0;
	}
}

function linkifyExistingMessages() {
	// console.log("linkifyExistingMessages")

	const messageTextElements =
		document.querySelectorAll(".message-text");

	for (const element of messageTextElements) {
		const text = element.textContent;

		element.textContent = "";
		appendTextWithLinks(element, text);
	}
}

function addPressHandlers(element, {
    holdDuration = 600,
    onTap,
    onHold,
}) {
    let holdTimer = null;
    let holdTriggered = false;
    let startX = 0;
    let startY = 0;

    function cancelHoldTimer() {
        if (holdTimer) {
            clearTimeout(holdTimer);
            holdTimer = null;
        }
    }

	function cancelPress() {
		cancelHoldTimer();
		holdTriggered = false;
	}

    element.addEventListener("pointerdown", (event) => {
		if (event.target.closest("a")) {
			return;
		}

        if (event.pointerType === "mouse" && event.button !== 0) {
            return;
        }

        holdTriggered = false;
        startX = event.clientX;
        startY = event.clientY;

        holdTimer = setTimeout(() => {
            holdTriggered = true;

            navigator.vibrate?.(40);

            onHold?.(event, element);
        }, holdDuration);
    });

    element.addEventListener("pointermove", (event) => {
        const distanceX = Math.abs(event.clientX - startX);
        const distanceY = Math.abs(event.clientY - startY);

        if (distanceX > 10 || distanceY > 10) {
            cancelHoldTimer();
        }
    });

    element.addEventListener("pointerup", (event) => {
        cancelHoldTimer();

		if (event.target.closest("a")) {
			holdTriggered = false;
			return;
		}

		if (!holdTriggered) {
            onTap?.(event, element);
        }

        holdTriggered = false;
    });

    element.addEventListener("pointercancel", cancelPress);
    element.addEventListener("pointerleave", cancelPress);

    element.addEventListener("contextmenu", (event) => {
		if (event.target.closest("a")) {
			return;
		}
        event.preventDefault();
    });
}


const chatBackdrop = document.getElementById("chat-backdrop");
const chatPopupMessage = document.getElementById("chat-popup-message")

function closeChatReactionPopup(event) {
	console.log("closeChatReactionPopup")

	const chatPopup = document.getElementById("chat-popup-box")
	const chatBackdrop = document.getElementById("chat-backdrop");
	const chatPopupMessage = document.getElementById("chat-popup-message")
	const chatReaction = document.getElementById("chat-reactions-box");

	document
		.querySelectorAll(".chat-reactions-box.open")
		.forEach((menu) => {
			menu.classList.remove("open");
			chatPopupMessage?.classList.remove("open");
			chatBackdrop?.classList.remove("open");
		});
		chatPopupMessage?.classList.remove("open");
		chatBackdrop?.classList.remove("open");
		chatPopup?.classList.remove("open");
		chatReaction?.classList.remove("open");
	}

function openMessageOptions(messageElement) {
	console.log("openMessageOptions")

	const chatPopup = document.getElementById("chat-popup-box")
	const chatPinButton = document.getElementById("chat-settings-pin")
	const chatReaction = document.getElementById("chat-reactions-box");

	chatReaction?.classList.remove("type-own", "type-other");

	const messageType = messageElement.classList.contains("message-own")
		? "own"
		: "other";

	const messageID = messageElement.dataset.messageId;
    document.getElementById("reaction-message-id").value = messageID;

	const reactionForm = document.getElementById("chat-reactions-box");
	document.getElementById("reaction-message-id").value = messageID;

	const targetID = `message-reactions-${messageID}`;

	reactionForm?.setAttribute(
		"hx-target",
		`#${CSS.escape(targetID)}`
	);

	const existingValues = JSON.parse(
    chatPinButton?.getAttribute("hx-vals") || "{}"
	);

	console.log("existing values: ", existingValues)

	const updatedValues = {
		...existingValues,
		"message-id": messageID,
	};

	chatPinButton?.setAttribute(
		"hx-vals",
		JSON.stringify(updatedValues)
	);

	const pinTarget = "#chat-settings-pin"

	const chatPopupMessage = document.getElementById("chat-popup-message");
	const popupSender = document.getElementById("popup-message-sender");
	const popupText = document.getElementById("popup-message-text");
	const popupTime = document.getElementById("popup-message-time");
	const sourceSender = messageElement.querySelector(".message-header");
	const sourceText = messageElement.querySelector(".message-text");
	const sourceTime = messageElement.querySelector(".message-body-footer");
	const hiddenInput = document.getElementById("message-type");

	if (popupSender) {
		popupSender.textContent = sourceSender?.textContent.trim() || "";
		popupSender.hidden = !sourceSender;
	}

	if (popupText) {
		popupText.replaceChildren();
		appendTextWithLinks(popupText, sourceText?.textContent || "");
	}

	if (popupTime) {
		popupTime.textContent = sourceTime?.textContent.trim() || "";
	}

	document
		.querySelectorAll(".message-selected")
		.forEach((element) => {
			element.classList.remove("message-selected");
		});


	if (hiddenInput && messageType) {
		hiddenInput.value = messageType;
	}

	chatPopup?.classList.add("open");
	chatReaction?.classList.add("open");
	chatReaction?.classList.add(`type-${messageType}`);
	messageElement.classList.add("message-selected");



	chatPopup?.addEventListener("click", closeChatReactionPopup, {
		once: true,
	});
}

function clearReplyComposer() {
	const form = document.getElementById("message-form");
	const preview = document.getElementById("reply-composer-preview");

	if (form) {
		delete form.dataset.replyToMessageId;
	}
	if (preview) {
		preview.hidden = true;
	}
}

function startReplyToSelectedMessage() {
	const messageElement = document.querySelector(".message.message-selected");
	if (!messageElement) {
		return;
	}

	const messageID = messageElement.dataset.messageId;
	const senderName = messageElement.dataset.senderName || "";
	const body = messageElement.querySelector(".message-text")?.textContent || "";
	const form = document.getElementById("message-form");
	const preview = document.getElementById("reply-composer-preview");
	const sender = document.getElementById("reply-composer-sender");
	const previewBody = document.getElementById("reply-composer-body");

	if (!messageID || !form || !preview || !sender || !previewBody) {
		return;
	}

	form.dataset.replyToMessageId = messageID;
	sender.textContent = senderName;
	previewBody.textContent = body;
	preview.hidden = false;

	messageElement.classList.remove("message-selected");
	document.getElementById("chat-popup-box")?.classList.remove("open");
	document.getElementById("chat-reactions-box")?.classList.remove("open");
	document.getElementById("chat-backdrop")?.classList.remove("open");

	document.getElementById("message-input")?.focus();
}

function scrollToRepliedMessage(replyPreview) {
	const messageID = replyPreview.dataset.replyToMessageId;
	if (!messageID) {
		return;
	}

	const message = document.querySelector(
		`.message[data-message-id="${CSS.escape(messageID)}"]`,
	);
	if (!message) {
		return;
	}

	message.scrollIntoView({ behavior: "smooth", block: "center" });
	message.classList.add("message-reply-highlight");
	window.setTimeout(() => {
		message.classList.remove("message-reply-highlight");
	}, 1400);
}

function closeMessageOptions() {
	// console.log("closeMessageOptions")
	document
		.querySelectorAll(".message-selected")
		.forEach((element) => {
			element.classList.remove("message-selected");
			chatBackdrop?.classList.remove("open");
			chatPopup?.classList.remove("open");
			// chatReaction?.classList.remove("open");
		});
}

function configureMessagePressHandlers() {
	// console.log("configureMessagePressHandlers")

	const messages = document.querySelectorAll(".message");

	for (const messageElement of messages) {
		configureSingleMessagePressHandler(messageElement)
	}
}

function configureSingleMessagePressHandler(messageElement) {
	// console.log("configureSingleMessagePressHandler")

	if (messageElement.dataset.pressHandlerConfigured === "true") {
		return;
	}

	messageElement.dataset.pressHandlerConfigured = "true";

	addPressHandlers(messageElement, {
		holdDuration: 600,

		onTap: (_event, element) => {
			console.log(
				"Tapped message",
				element.dataset.messageId,
			);
		},

		onHold: (_event, element) => {
			openMessageOptions(

				element,
			);
		},
	});
}

const chatReactionsBox = document.getElementById("chat-reactions-box")
chatReactionsBox?.addEventListener("htmx:afterRequest", appendMessageReaction);
document.addEventListener("click", (event) => {
	if (!(event.target instanceof Element)) {
		return;
	}

	if (event.target.closest("#chat-message-reply")) {
		startReplyToSelectedMessage();
		return;
	}
	if (event.target.closest("#reply-composer-cancel")) {
		clearReplyComposer();
		return;
	}

	const replyPreview = event.target.closest(".message-reply-preview");
	if (replyPreview) {
		scrollToRepliedMessage(replyPreview);
	}
});

document.addEventListener("submit", handleMessageFormSubmit);
configureMessagePressHandlers();
linkifyExistingMessages();
scrollMessagesToBottom();

function closeAddMenu() {
	// console.log("closeAddMenu")
	addMenu?.classList.remove("open");
	sideMenuBackdrop?.classList.remove("open");
}

document.body.addEventListener("htmx:afterSwap", (event) => {
	const swappedElement = event.detail.target;

	if (
		!(swappedElement instanceof Element) ||
		!swappedElement.matches(".chats-content-box") ||
		!document.getElementById("messages")
	) {
		return;
	}

	configureMessagePressHandlers();
	linkifyExistingMessages();
	scrollMessagesToBottom();
});

const members = Array.from(
  document.querySelectorAll(".chat-member"),
  (element) => ({
    userID: element.dataset.memberId,
    displayName: element.dataset.displayName,
  }),
);

// console.log(document.querySelectorAll(".chat-member").length);

// for (const member of members) {
// 	console.log("userID", member.userID);
// 	console.log('displayName: ', member.displayName);
// };

const input = document.getElementById("message-input");

let userTag = "";
let tagging = false;
let caret = 0;

input.addEventListener("input", () => {
	const selection = window.getSelection();

	if (!selection || selection.rangeCount == 0) {
		return;
	}

	const caretRange = selection.getRangeAt(0);
	const beforeCaret = caretRange.cloneRange();

	beforeCaret.selectNodeContents(input);
	beforeCaret.setEnd(caretRange.endContainer, caretRange.endOffset);

	const textBeforeCaret = beforeCaret.toString();
	const mentionMatch = textBeforeCaret.match(/(?:^|\s)(@[^\s@]*)$/);

	if (!mentionMatch) {
		tagging = false;
		userTag = "";
		return;
	}

	tagging = true;
	userTag = mentionMatch[1];
	let taggedID = ""
	let taggedName = ""

	for (const member of members) {
		// console.log("userTag: ", userTag, ", member.DisplayName: ", member.displayName);
		if (userTag.toLowerCase() === "@" + member.displayName.toLowerCase()) {
			// console.log("TAG: ", userTag);
			taggedID = member.userID;
			taggedName = member.displayName;
			break
		};
	}

	if (taggedName !== "") {
		const userTagHandle = document.createElement("span");

		userTagHandle.textContent = `@${taggedName}`;
		userTagHandle.classList.add("user-tag");
		userTagHandle.dataset.userId = taggedID;
		userTagHandle.contentEditable = "false";

		const mentionRange = caretRange.cloneRange();
		const mentionStart = caretRange.endOffset - userTag.length;

		if (caretRange.endContainer.nodeType !== Node.TEXT_NODE || mentionStart < 0) {
			return;
		}

		mentionRange.setStart(caretRange.endContainer, mentionStart);
		mentionRange.deleteContents();
		mentionRange.insertNode(userTagHandle);

		const space = document.createTextNode("\u00a0");
		userTagHandle.after(space);

		const nextRange = document.createRange();
		nextRange.setStart(space, space.length);
		nextRange.collapse(true);

		selection.removeAllRanges();
		selection.addRange(nextRange);

		tagging = false;
		userTag = "";
	}

	// console.log("tagged User:", taggedName);
	// console.log("tagged id:  ", taggedID);
});
