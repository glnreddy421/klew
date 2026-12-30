import { createContext, useContext } from 'react'

const ReachContext = createContext(null)

/** Shares openReach({ from | to: row }), which opens the Reach screen with one end filled in. */
export function ReachProvider({ value, children }) {
  return <ReachContext.Provider value={value}>{children}</ReachContext.Provider>
}

export function useOpenReach() {
  return useContext(ReachContext)
}
