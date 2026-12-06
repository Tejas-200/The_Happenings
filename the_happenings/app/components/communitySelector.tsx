"use client";

import { useRef, useState } from "react";

interface CommunitySelectorProps {
  communities: Array<{ id: string; name: string }>;
}

export default function CommunitySelector({ communities }: CommunitySelectorProps) {
  const [query, setQuery] = useState("");
  const [selectedCommunityId, setSelectedCommunityId] = useState("");
  const [isOpen, setIsOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(-1);
  const inputRef = useRef<HTMLInputElement>(null);
  const normalizedQuery = query.trim().toLocaleLowerCase();
  const filteredCommunities = communities.filter((community) =>
    community.name.toLocaleLowerCase().includes(normalizedQuery),
  );
  const activeCommunity = filteredCommunities[activeIndex];

  function selectCommunity(community: CommunitySelectorProps["communities"][number]) {
    setQuery(community.name);
    setSelectedCommunityId(community.id);
    setIsOpen(false);
    setActiveIndex(-1);
    inputRef.current?.setCustomValidity("");
  }

  return (
    <div className="flex flex-col gap-1">
      <label htmlFor="community" className="text-sm font-bold text-gray-700">
        Community
      </label>
      <div
        className="relative"
        onBlur={(event) => {
          const nextTarget = event.relatedTarget;
          if (!(nextTarget instanceof Node) || !event.currentTarget.contains(nextTarget)) {
            setIsOpen(false);
            setActiveIndex(-1);
          }
        }}
      >
        <input
          ref={inputRef}
          id="community"
          type="text"
          role="combobox"
          aria-autocomplete="list"
          aria-expanded={isOpen}
          aria-controls="community-options"
          aria-activedescendant={
            activeCommunity ? `community-option-${activeCommunity.id}` : undefined
          }
          aria-describedby="community-selector-help"
          autoComplete="off"
          required
          value={query}
          onFocus={() => {
            setIsOpen(true);
            setActiveIndex(-1);
          }}
          onChange={(event) => {
            setQuery(event.target.value);
            setSelectedCommunityId("");
            setIsOpen(true);
            setActiveIndex(-1);
            event.currentTarget.setCustomValidity(
              event.target.value ? "Choose a community from the list." : "",
            );
          }}
          onKeyDown={(event) => {
            if (event.key === "ArrowDown" && filteredCommunities.length > 0) {
              event.preventDefault();
              setIsOpen(true);
              setActiveIndex((index) => (index + 1) % filteredCommunities.length);
            } else if (event.key === "ArrowUp" && filteredCommunities.length > 0) {
              event.preventDefault();
              setIsOpen(true);
              setActiveIndex((index) =>
                index <= 0 ? filteredCommunities.length - 1 : index - 1,
              );
            } else if (event.key === "Enter" && isOpen) {
              event.preventDefault();
              if (activeCommunity) {
                selectCommunity(activeCommunity);
              }
            } else if (event.key === "Escape") {
              setIsOpen(false);
              setActiveIndex(-1);
            }
          }}
          placeholder="Search or select a community"
          className="w-full rounded border border-gray-300 p-2 text-black"
        />
        <input type="hidden" name="communityId" value={selectedCommunityId} />

        {isOpen && (
          <ul
            id="community-options"
            role="listbox"
            className="absolute z-10 mt-1 max-h-60 w-full overflow-y-auto rounded border border-gray-300 bg-white py-1 shadow-lg"
          >
            {filteredCommunities.length > 0 ? (
              filteredCommunities.map((community, index) => (
                <li
                  key={community.id}
                  id={`community-option-${community.id}`}
                  role="option"
                  aria-selected={selectedCommunityId === community.id}
                >
                  <button
                    type="button"
                    tabIndex={-1}
                    onMouseDown={(event) => event.preventDefault()}
                    onMouseEnter={() => setActiveIndex(index)}
                    onClick={() => selectCommunity(community)}
                    className={`w-full px-3 py-2 text-left text-sm text-black hover:bg-blue-50 ${
                      activeIndex === index ? "bg-blue-50" : ""
                    }`}
                  >
                    {community.name}
                  </button>
                </li>
              ))
            ) : (
              <li role="option" aria-disabled="true" className="px-3 py-2 text-sm text-gray-500">
                No matching communities
              </li>
            )}
          </ul>
        )}
      </div>
      <p id="community-selector-help" className="text-xs text-gray-600">
        Type to search, or open the field to browse and select a community.
      </p>
    </div>
  );
}
