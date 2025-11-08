# Implementation plan

## Goals
- Implement a generic holder for xml items of type T:
    - holds item retrievable by unique keys
      -> type of T must have Keys() method to retrieve unique keys
    - items also retrievable by iteration over all items
    - items also retrievable by reference keys that match multiple items
      -> type of T CAN HAVE References() method to retrieve back-reference keys
      -> references are not unique but tagged with a type: a single item T can return eg. 2 referneces for type "a" and 1 for "b". Lookup takes type and key.
    - Items should be tagged with a SourceInfo
      -> We should be able to add items by subsquent calls to Parse
      -> Parse takes the file path items should also be tagged with the file path and optional metadata of another generic type M. So the Items stored are of ParsedItem {
                                                    T
                                                    M
                                                    Path string
                                                  }
    - If parse() returns errors on unmarshalling, these get reported to the caller   
    - It should be safe for concurrent reads (not writes)

- Implement a differ betwwen two holders:
    - Finds items in one but not in the other

- Currently we have a feature that should not be implemented again:
    - graceful comparison of old items with new items
    - we expect the lib to be reset on completely new data ingestion, so we need a reset function
